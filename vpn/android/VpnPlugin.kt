package dev.mygo

import android.app.Activity
import android.app.Application
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.content.res.Configuration
import android.graphics.Color
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import androidx.core.app.NotificationCompat
import androidx.core.content.ContextCompat
import org.json.JSONArray
import org.json.JSONObject
import java.net.Inet4Address
import java.net.Inet6Address
import java.net.InetAddress

class VpnPlugin : MyGoPlugin {
    init {
        Handler(Looper.getMainLooper()).post {
            NetworkMonitor.start(PluginHost.context)
            ResumeCover.install(PluginHost.context)
        }
    }

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        NetworkMonitor.start(PluginHost.context)
        ResumeCover.install(PluginHost.context)
        when (method) {
            "prepare" -> {
                val intent = VpnService.prepare(PluginHost.context)
                if (intent == null) {
                    reply.success(JSONObject().put("network", NetworkMonitor.snapshot()))
                    return
                }
                PluginHost.startForResult(intent) { code, _ ->
                    if (code == Activity.RESULT_OK) {
                        reply.success(JSONObject().put("network", NetworkMonitor.snapshot()))
                    } else {
                        reply.failure(PluginFailure("Canceled", "VPN permission declined"))
                    }
                }
            }
            "startService" -> {
                val title = args.optString("title", "tsudoku")
                TsudokuVpnService.ensureStarted(
                    PluginHost.context,
                    title,
                    onReady = { reply.success(JSONObject().put("network", NetworkMonitor.snapshot())) },
                    onError = { reply.failure(PluginFailure("Service", it)) },
                )
            }
            "open" -> {
                val title = args.optString("title", "tsudoku")
                val mtu = args.optInt("mtu", 1500)
                val addresses = args.optJSONArray("addresses").toStrings()
                val dns = args.optJSONArray("dns").toStrings()
                val routes = args.optJSONArray("routes").toStrings()
                val establish = {
                    TsudokuVpnService.ensureStarted(
                        PluginHost.context,
                        title,
                        onReady = { svc ->
                            try {
                                val fd = svc.openTun(mtu, addresses, dns, routes)
                                reply.success(JSONObject().put("fd", fd).put("network", NetworkMonitor.snapshot()))
                            } catch (e: PluginFailure) {
                                reply.failure(e)
                            } catch (e: Exception) {
                                reply.failure(PluginFailure("Open", e.message ?: e.toString()))
                            }
                        },
                        onError = { reply.failure(PluginFailure("Service", it)) },
                    )
                }
                val consent = VpnService.prepare(PluginHost.context)
                if (consent == null) {
                    establish()
                } else {
                    PluginHost.startForResult(consent) { code, _ ->
                        if (code == Activity.RESULT_OK) {
                            establish()
                        } else {
                            reply.failure(PluginFailure("Canceled", "VPN permission declined"))
                        }
                    }
                }
            }
            "stop" -> {
                TsudokuVpnService.stop()
                reply.success(null)
            }
            "network" -> {
                reply.success(NetworkMonitor.snapshot())
            }
            "setTheme" -> {
                ResumeCover.setTheme(args.optString("theme", ""))
                reply.success(null)
            }
            "frameShown" -> {
                ResumeCover.frameShown()
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("NoMethod", method))
        }
    }
}

private fun JSONArray?.toStrings(): List<String> {
    if (this == null) return emptyList()
    val out = ArrayList<String>(length())
    for (i in 0 until length()) {
        val s = optString(i)
        if (s.isNotEmpty()) out.add(s)
    }
    return out
}

/**
 * Covers SurfaceView's empty buffer across stop/start transitions so returning
 * from background shows the app's paper tone instead of a black hole-punch
 * while EGL and shaders warm up.
 */
internal object ResumeCover : Application.ActivityLifecycleCallbacks {
    private var installed = false
    private var stopped = false
    private var themePref = ""
    private var cover: View? = null
    private val handler = Handler(Looper.getMainLooper())
    private val fallbackHide = Runnable { hide() }

    fun install(context: Context) {
        if (installed) return
        val app = context.applicationContext as? Application ?: return
        installed = true
        app.registerActivityLifecycleCallbacks(this)
    }

    fun setTheme(pref: String) {
        themePref = pref
        val ctx = HostImpl.activity ?: PluginHost.context
        cover?.setBackgroundColor(paperColor(ctx))
    }

    fun frameShown() {
        handler.removeCallbacks(fallbackHide)
        val v = cover ?: return
        if (v.visibility != View.VISIBLE) return
        // Defer one UI turn so SurfaceFlinger latches Go's swapped EGL buffer first.
        v.post { hide() }
    }

    private fun paperColor(ctx: Context): Int {
        val dark = when (themePref) {
            "dark" -> true
            "light" -> false
            else -> (ctx.resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES
        }
        return if (dark) Color.parseColor("#22211E") else Color.parseColor("#F4F2EC")
    }

    private fun ensureCover(a: Activity): View? {
        val content = a.findViewById<FrameLayout>(android.R.id.content) ?: return null
        var v = cover
        if (v == null || v.context !== a) {
            (v?.parent as? ViewGroup)?.removeView(v)
            v = View(a).apply {
                isClickable = false
                isFocusable = false
                importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
                visibility = View.GONE
            }
            cover = v
        }
        if (v.parent !== content) {
            (v.parent as? ViewGroup)?.removeView(v)
            content.addView(v, FrameLayout.LayoutParams(FrameLayout.LayoutParams.MATCH_PARENT, FrameLayout.LayoutParams.MATCH_PARENT))
        }
        v.setBackgroundColor(paperColor(a))
        v.bringToFront()
        return v
    }

    private fun show(a: Activity) {
        handler.removeCallbacks(fallbackHide)
        ensureCover(a)?.visibility = View.VISIBLE
    }

    private fun hide() {
        handler.removeCallbacks(fallbackHide)
        cover?.visibility = View.GONE
    }

    override fun onActivityCreated(a: Activity, savedInstanceState: Bundle?) {
        if (a !is MyGoActivity) return
        if (stopped) show(a)
    }

    override fun onActivityStarted(a: Activity) {
        if (a !is MyGoActivity) return
        if (stopped) {
            stopped = false
            show(a)
            // Exit background mode before SurfaceCreated/Choreographer so the first VSYNC draws.
            Go.ask(Event.background(false))
            handler.postDelayed(fallbackHide, 450)
        }
    }

    override fun onActivityResumed(a: Activity) {}
    override fun onActivityPaused(a: Activity) {}

    override fun onActivityStopped(a: Activity) {
        if (a !is MyGoActivity) return
        stopped = true
        show(a)
    }

    override fun onActivitySaveInstanceState(a: Activity, outState: Bundle) {}

    override fun onActivityDestroyed(a: Activity) {
        if (a !is MyGoActivity) return
        handler.removeCallbacks(fallbackHide)
        if (cover?.context === a) {
            (cover?.parent as? ViewGroup)?.removeView(cover)
            cover = null
        }
    }
}

/** Tracks the active non-VPN underlying network for DNS, IPv6 and LAN reachability. */
internal object NetworkMonitor {
    private var started = false
    private lateinit var cm: ConnectivityManager
    private val networks = LinkedHashSet<Network>()
    @Volatile
    var current: Network? = null
        private set
    @Volatile
    var dns: List<String> = emptyList()
        private set
    @Volatile
    var has6: Boolean = false
        private set
    @Volatile
    var lan: String = ""
        private set

    fun start(context: Context) {
        if (started) return
        started = true
        cm = context.applicationContext.getSystemService(ConnectivityManager::class.java)
        val handler = Handler(Looper.getMainLooper())
        val req = NetworkRequest.Builder()
            .addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
            .addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)
            .build()

        // Seed from activeNetwork before callbacks arrive.
        runCatching {
            val active = cm.activeNetwork
            val caps = active?.let { cm.getNetworkCapabilities(it) }
            if (active != null && caps?.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN) == true) {
                current = active
                readLink(cm.getLinkProperties(active))
            }
        }
        PluginHost.emit("vpn", "network", snapshot())

        val callback = object : ConnectivityManager.NetworkCallback() {
            override fun onAvailable(network: Network) {
                networks.add(network)
                pickAndPublish()
            }

            override fun onCapabilitiesChanged(network: Network, networkCapabilities: NetworkCapabilities) {
                networks.add(network)
                pickAndPublish()
            }

            override fun onLinkPropertiesChanged(network: Network, linkProperties: LinkProperties) {
                networks.add(network)
                pickAndPublish()
            }

            override fun onLost(network: Network) {
                networks.remove(network)
                if (current == network) current = null
                pickAndPublish()
            }
        }

        runCatching {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                cm.registerBestMatchingNetworkCallback(req, object : ConnectivityManager.NetworkCallback() {
                    override fun onAvailable(network: Network) {
                        current = network
                        publish()
                    }
                    override fun onCapabilitiesChanged(network: Network, caps: NetworkCapabilities) {
                        current = network
                        publish()
                    }
                    override fun onLinkPropertiesChanged(network: Network, lp: LinkProperties) {
                        current = network
                        publish()
                    }
                    override fun onLost(network: Network) {
                        if (current == network) current = null
                        publish()
                    }
                }, handler)
            } else {
                cm.registerNetworkCallback(req, callback, handler)
            }
        }
    }

    private fun pickAndPublish() {
        var best: Network? = null
        var bestScore = -1
        for (n in networks) {
            val caps = runCatching { cm.getNetworkCapabilities(n) }.getOrNull() ?: continue
            if (!caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)) continue
            var score = 0
            if (caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)) score += 100
            score += when {
                caps.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) -> 30
                caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) -> 20
                caps.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR) -> 10
                else -> 1
            }
            if (score > bestScore) {
                bestScore = score
                best = n
            }
        }
        current = best
        publish()
    }

    private fun readLink(lp: LinkProperties?): Boolean {
        val newDns = lp?.dnsServers?.mapNotNull { it.hostAddress?.substringBefore('%') } ?: emptyList()
        val newHas6 = lp?.linkAddresses?.any { isGlobalIPv6(it.address) } == true
        val newLan = lp?.linkAddresses?.firstNotNullOfOrNull { la ->
            (la.address as? Inet4Address)?.takeIf { it.isSiteLocalAddress }?.hostAddress
        } ?: ""
        val changed = newDns != dns || newHas6 != has6 || newLan != lan
        dns = newDns
        has6 = newHas6
        lan = newLan
        return changed
    }

    private fun publish() {
        val lp = current?.let { runCatching { cm.getLinkProperties(it) }.getOrNull() }
        val changed = readLink(lp)
        TsudokuVpnService.instance?.updateUnderlying(current)
        if (changed) {
            PluginHost.emit("vpn", "network", snapshot())
        }
    }

    fun snapshot(): JSONObject = JSONObject()
        .put("dns", JSONArray(dns))
        .put("has6", has6)
        .put("lan", lan)

    private fun isGlobalIPv6(a: InetAddress): Boolean {
        if (a !is Inet6Address) return false
        if (a.isAnyLocalAddress || a.isLoopbackAddress || a.isLinkLocalAddress || a.isSiteLocalAddress || a.isMulticastAddress) {
            return false
        }
        val b0 = a.address[0].toInt() and 0xff
        return (b0 and 0xfe) != 0xfc // exclude fc00::/7 ULA
    }
}

class TsudokuVpnService : VpnService() {
    private var currentTitle: String = "tsudoku"
    private var lastUnderlying: Network? = null
    private var underlyingSet: Boolean = false

    override fun onCreate() {
        super.onCreate()
        ensureChannel()
        instance = this
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_DISCONNECT) {
            PluginHost.emit("vpn", "revoked", null)
            stopVpn()
            return START_NOT_STICKY
        }
        intent?.getStringExtra(EXTRA_TITLE)?.takeIf { it.isNotEmpty() }?.let {
            currentTitle = it
        }
        promoteForeground()
        instance = this
        val waiters = ArrayList(pending)
        pending.clear()
        for (w in waiters) w(this)
        return START_STICKY
    }

    override fun onRevoke() {
        PluginHost.emit("vpn", "revoked", null)
        stopVpn()
        super.onRevoke()
    }

    override fun onDestroy() {
        if (instance === this) instance = null
        super.onDestroy()
    }

    private fun promoteForeground() {
        val note = buildNotification(currentTitle)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startForeground(NOTIFICATION_ID, note, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
        } else {
            startForeground(NOTIFICATION_ID, note)
        }
    }

    fun updateTitle(title: String) {
        if (title.isNotEmpty() && title != currentTitle) {
            currentTitle = title
            getSystemService(NotificationManager::class.java)
                ?.notify(NOTIFICATION_ID, buildNotification(currentTitle))
        }
    }

    fun updateUnderlying(network: Network?) {
        if (underlyingSet && network == lastUnderlying) return
        lastUnderlying = network
        underlyingSet = true
        runCatching {
            setUnderlyingNetworks(if (network != null) arrayOf(network) else null)
        }
    }

    fun openTun(mtu: Int, addresses: List<String>, dns: List<String>, routes: List<String>): Int {
        val b = Builder()
            .setSession("tsudoku")
            .setMtu(mtu)
            .setBlocking(false)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            b.setMetered(false)
        }
        val openIntent = PendingIntent.getActivity(
            this,
            0,
            Intent(this, MyGoActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        b.setConfigureIntent(openIntent)
        // The app's own sockets, the core's, reach the network beside the TUN.
        b.addDisallowedApplication(packageName)
        val net = NetworkMonitor.current
        if (net != null) b.setUnderlyingNetworks(arrayOf(net))
        lastUnderlying = net
        underlyingSet = true

        for (cidr in addresses) {
            val parts = cidr.split('/')
            if (parts.size == 2) {
                b.addAddress(parts[0], parts[1].toInt())
            }
        }
        for (d in dns) {
            b.addDnsServer(d)
        }
        for (cidr in routes) {
            val parts = cidr.split('/')
            if (parts.size == 2) {
                b.addRoute(parts[0], parts[1].toInt())
            }
        }

        val pfd = b.establish() ?: throw PluginFailure("Establish", "Android refused to establish the VPN interface")
        return pfd.detachFd()
    }

    fun stopVpn() {
        lastUnderlying = null
        underlyingSet = false
        if (instance === this) instance = null
        @Suppress("DEPRECATION")
        stopForeground(true)
        stopSelf()
    }

    private fun ensureChannel() {
        val nm = getSystemService(NotificationManager::class.java) ?: return
        val ch = NotificationChannel(CHANNEL_ID, "VPN", NotificationManager.IMPORTANCE_LOW).apply {
            setShowBadge(false)
        }
        nm.createNotificationChannel(ch)
    }

    private fun buildNotification(title: String): Notification {
        val open = PendingIntent.getActivity(
            this,
            0,
            Intent(this, MyGoActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        val disconnect = PendingIntent.getService(
            this,
            1,
            Intent(this, TsudokuVpnService::class.java).setAction(ACTION_DISCONNECT),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        val icon = applicationInfo.icon.takeIf { it != 0 } ?: android.R.drawable.ic_lock_lock
        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(icon)
            .setContentTitle("tsudoku")
            .setContentText(title)
            .setContentIntent(open)
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .setCategory(NotificationCompat.CATEGORY_SERVICE)
            .addAction(0, "Disconnect", disconnect)
            .build()
    }

    companion object {
        private const val CHANNEL_ID = "tsudoku.vpn"
        private const val NOTIFICATION_ID = 0x7531
        private const val ACTION_DISCONNECT = "io.github.sudokuascii.tsudoku.DISCONNECT"
        private const val EXTRA_TITLE = "title"

        @Volatile
        var instance: TsudokuVpnService? = null
            internal set

        private val pending = ArrayList<(TsudokuVpnService) -> Unit>()

        fun ensureStarted(
            context: Context,
            title: String,
            onReady: (TsudokuVpnService) -> Unit,
            onError: (String) -> Unit,
        ) {
            val existing = instance
            if (existing != null) {
                existing.updateTitle(title)
                onReady(existing)
                return
            }
            pending.add(onReady)
            try {
                val intent = Intent(context, TsudokuVpnService::class.java).putExtra(EXTRA_TITLE, title)
                ContextCompat.startForegroundService(context, intent)
            } catch (e: Exception) {
                pending.remove(onReady)
                onError(e.message ?: e.toString())
            }
        }

        fun stop() {
            pending.clear()
            instance?.stopVpn()
        }
    }
}
