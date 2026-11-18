package dev.mygo

import android.Manifest
import android.app.Activity
import android.app.Application
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.ApplicationInfo
import android.content.pm.PackageManager
import android.content.pm.ServiceInfo
import android.content.res.Configuration
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.drawable.Icon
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
import android.service.quicksettings.Tile
import android.service.quicksettings.TileService
import android.view.Choreographer
import android.view.Display
import android.view.Surface
import android.view.SurfaceHolder
import android.view.SurfaceView
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import androidx.core.app.NotificationCompat
import androidx.core.content.ContextCompat
import androidx.core.graphics.drawable.IconCompat
import org.json.JSONArray
import org.json.JSONObject
import java.net.Inet4Address
import java.net.Inet6Address
import java.net.InetAddress
import java.util.Locale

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
                val appMode = args.optString("appMode", "")
                val apps = args.optJSONArray("apps").toStrings()
                val establish = {
                    TsudokuVpnService.ensureStarted(
                        PluginHost.context,
                        title,
                        onReady = { svc ->
                            try {
                                val fd = svc.openTun(mtu, addresses, dns, routes, appMode, apps)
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
            "apps" -> {
                val ctx = PluginHost.context
                Thread {
                    try {
                        reply.success(JSONObject().put("apps", AppCatalog.list(ctx)))
                    } catch (e: Exception) {
                        reply.failure(PluginFailure("Apps", e.message ?: e.toString()))
                    }
                }.start()
            }
            "syncState" -> {
                VpnUiState.update(
                    PluginHost.context,
                    phase = args.optString("phase", "idle"),
                    node = args.optString("node", ""),
                    hasNode = args.optBoolean("hasNode", false),
                    zh = args.optBoolean("zh", VpnUiState.zh),
                )
                reply.success(null)
            }
            "drainPending" -> {
                val out = VpnBridge.drain()
                reply.success(out)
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

/** Coordinates Quick Settings tile and Always-on VPN events across cold headless starts. */
internal object VpnBridge {
    @Volatile private var ready = false
    @Volatile private var pendingTile = false
    @Volatile private var pendingConnect = false

    fun requestTileToggle() {
        if (ready) {
            PluginHost.emit("vpn", "tileToggle", null)
        } else {
            pendingTile = true
            PluginHost.emit("vpn", "tileToggle", null)
        }
    }

    fun requestAlwaysOnConnect() {
        if (ready) {
            PluginHost.emit("vpn", "alwaysOnConnect", null)
        } else {
            pendingConnect = true
            PluginHost.emit("vpn", "alwaysOnConnect", null)
        }
    }

    @Synchronized
    fun drain(): JSONObject {
        ready = true
        val t = pendingTile
        val c = pendingConnect
        pendingTile = false
        pendingConnect = false
        return JSONObject().put("tile", t).put("connect", c)
    }
}

/** Shared localized state for the foreground VPN notification and Quick Settings tile. */
internal object VpnUiState {
    @Volatile var phase: String = "idle"
        private set
    @Volatile var node: String = ""
        private set
    @Volatile var hasNode: Boolean = false
        private set
    @Volatile var zh: Boolean = Locale.getDefault().language.startsWith("zh")
        private set
    @Volatile var synced: Boolean = false
        private set

    fun update(ctx: Context, phase: String, node: String, hasNode: Boolean, zh: Boolean) {
        this.phase = phase
        this.node = node
        this.hasNode = hasNode
        this.zh = zh
        this.synced = true
        TsudokuVpnService.instance?.refreshNotification()
        TsudokuTileService.requestSync(ctx)
    }
}

/**
 * Draws a crisp, true alpha-masked 3×3 Sudoku monochrome mark for Android's
 * status bar notification and Quick Settings tile (avoiding solid-masked launcher blobs).
 */
internal object StatusGlyph {
    @Volatile private var cachedPx = 0
    @Volatile private var cachedBmp: Bitmap? = null

    private fun bitmap(ctx: Context): Bitmap {
        val d = ctx.resources.displayMetrics.density.coerceAtLeast(1f)
        val sz = (24f * d).toInt().coerceAtLeast(24)
        cachedBmp?.let { if (cachedPx == sz) return it }

        val bmp = Bitmap.createBitmap(sz, sz, Bitmap.Config.ARGB_8888)
        val cv = Canvas(bmp)
        val pad = 2.5f * d
        val stroke = (1.7f * d).coerceAtLeast(1.5f)
        val thin = (1.1f * d).coerceAtLeast(1f)
        val left = pad
        val top = pad
        val right = sz - pad
        val bottom = sz - pad
        val span = right - left

        val outer = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            color = Color.WHITE
            style = Paint.Style.STROKE
            strokeWidth = stroke
        }
        val inner = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            color = Color.argb(220, 255, 255, 255)
            style = Paint.Style.STROKE
            strokeWidth = thin
        }
        val fill = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            color = Color.WHITE
            style = Paint.Style.FILL
        }

        val r = 2f * d
        cv.drawRoundRect(left, top, right, bottom, r, r, outer)
        val c1 = left + span / 3f
        val c2 = left + span * 2f / 3f
        cv.drawLine(c1, top, c1, bottom, inner)
        cv.drawLine(c2, top, c2, bottom, inner)
        cv.drawLine(left, c1, right, c1, inner)
        cv.drawLine(left, c2, right, c2, inner)
        // Signature filled cell in the bottom-right corner (tsudoku's accent square).
        val cellInset = 1.2f * d
        cv.drawRect(c2 + cellInset, c2 + cellInset, right - cellInset, bottom - cellInset, fill)

        cachedPx = sz
        cachedBmp = bmp
        return bmp
    }

    fun compat(ctx: Context): IconCompat = IconCompat.createWithBitmap(bitmap(ctx))
    fun platform(ctx: Context): Icon = Icon.createWithBitmap(bitmap(ctx))
}

/** Lists installed network-capable Android apps off the UI thread, cached by package count & locale. */
internal object AppCatalog {
    @Volatile private var cacheKey = ""
    @Volatile private var cached: JSONArray? = null

    fun list(ctx: Context): JSONArray {
        val pm = ctx.packageManager
        @Suppress("DEPRECATION")
        val pkgs = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            pm.getInstalledPackages(PackageManager.PackageInfoFlags.of(PackageManager.GET_PERMISSIONS.toLong()))
        } else {
            pm.getInstalledPackages(PackageManager.GET_PERMISSIONS)
        }
        val key = "${pkgs.size}:${Locale.getDefault().toLanguageTag()}"
        cached?.let { if (cacheKey == key) return it }

        data class Entry(val pkg: String, val name: String, val system: Boolean)
        val self = ctx.packageName
        val entries = ArrayList<Entry>(pkgs.size)
        for (pi in pkgs) {
            val pkg = pi.packageName ?: continue
            if (pkg == self) continue
            val ai = pi.applicationInfo ?: continue
            val perms = pi.requestedPermissions
            if (perms == null || !perms.contains(Manifest.permission.INTERNET)) continue
            val label = runCatching { ai.loadLabel(pm).toString().trim() }.getOrDefault("").ifEmpty { pkg }
            val isSys = (ai.flags and ApplicationInfo.FLAG_SYSTEM) != 0 &&
                (ai.flags and ApplicationInfo.FLAG_UPDATED_SYSTEM_APP) == 0
            entries.add(Entry(pkg, label, isSys))
        }
        entries.sortWith(compareBy<Entry> { it.system }.thenBy(String.CASE_INSENSITIVE_ORDER) { it.name }.thenBy { it.pkg })

        val arr = JSONArray()
        for (e in entries) {
            arr.put(JSONObject().put("pkg", e.pkg).put("name", e.name).put("system", e.system))
        }
        cacheKey = key
        cached = arr
        return arr
    }
}

/**
 * Covers SurfaceView's empty buffer across stop/start transitions so returning
 * from background shows the app's paper tone instead of a black hole-punch
 * while EGL and shaders warm up.
 */
internal object ResumeCover : Application.ActivityLifecycleCallbacks {
    private var installed = false
    private var stopped = false
    private var cold = false // the window is new: Go takes longer to draw
    private var themePref = ""
    private var cover: View? = null
    private var shows = 0 // each show; a hide meant for one before it does not lift it
    private val handler = Handler(Looper.getMainLooper())
    private val fallbackHide = Runnable { hide() }

    fun install(context: Context) {
        if (installed) return
        val app = context.applicationContext as? Application ?: return
        installed = true
        app.registerActivityLifecycleCallbacks(this)
        val a = HostImpl.activity ?: return // it came before the callbacks
        Smooth.apply(a)
        if (a is MyGoActivity && !HostImpl.drew) {
            show(a)
            handler.postDelayed(fallbackHide, 4000)
        }
    }

    fun setTheme(pref: String) {
        themePref = pref
        val ctx = HostImpl.activity ?: PluginHost.context
        cover?.setBackgroundColor(paperColor(ctx))
    }

    fun frameShown() {
        handler.post { lift() } // on the main thread, which Choreographer needs
    }

    private fun lift() {
        val v = cover ?: return
        if (v.visibility != View.VISIBLE) return
        // A frame before the surface was made drew nothing: Go tells again.
        if (!surfaceReady(v.rootView)) return
        handler.removeCallbacks(fallbackHide)
        val n = shows
        // A vsync and a UI turn, for SurfaceFlinger to latch Go's buffer first.
        Choreographer.getInstance().postFrameCallback { v.post { if (n == shows) hide() } }
    }

    private fun surfaceReady(v: View): Boolean = when (v) {
        is SurfaceView -> v.isShown && v.width > 0 && v.holder.surface.isValid
        is ViewGroup -> (0 until v.childCount).any { surfaceReady(v.getChildAt(it)) }
        else -> false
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
        val paper = paperColor(a)
        v.setBackgroundColor(paper)
        a.window.decorView.setBackgroundColor(paper) // not the theme's black, at the edges
        v.bringToFront()
        return v
    }

    private fun show(a: Activity) {
        handler.removeCallbacks(fallbackHide)
        shows++
        ensureCover(a)?.visibility = View.VISIBLE
    }

    private fun hide() {
        handler.removeCallbacks(fallbackHide)
        cover?.visibility = View.GONE
    }

    override fun onActivityCreated(a: Activity, savedInstanceState: Bundle?) {
        if (a !is MyGoActivity) return
        // Every window is covered until Go has drawn in it: the splash
        // holds only the first of a process, and lets go a frame early.
        stopped = true
        cold = true
        Smooth.apply(a)
    }

    override fun onActivityStarted(a: Activity) {
        if (a !is MyGoActivity) return
        if (stopped) {
            stopped = false
            show(a)
            // Exit background mode before SurfaceCreated/Choreographer so the first VSYNC draws.
            Go.ask(Event.background(false))
            handler.postDelayed(fallbackHide, if (cold) 4000 else 1500)
            cold = false
        }
    }

    override fun onActivityResumed(a: Activity) {
        if (a is MyGoActivity) Smooth.apply(a)
    }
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

/** Tracks the active non-VPN underlying network for DNS, IPv6, LAN and seamless Wi-Fi ↔ 5G roaming. */
internal object NetworkMonitor {
    private var started = false
    private lateinit var cm: ConnectivityManager
    private val networks = LinkedHashSet<Network>()
    private var lastPublishedNet: Network? = null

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
                lastPublishedNet = active
                readLink(cm.getLinkProperties(active))
            }
        }
        PluginHost.emit("vpn", "network", snapshot(false))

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
        val net = current
        val switched = net != null && net != lastPublishedNet
        if (net != null) {
            lastPublishedNet = net
        }
        val lp = net?.let { runCatching { cm.getLinkProperties(it) }.getOrNull() }
        val changed = readLink(lp)
        TsudokuVpnService.instance?.updateUnderlying(net)
        if (changed || switched) {
            PluginHost.emit("vpn", "network", snapshot(switched))
        }
    }

    fun snapshot(switched: Boolean = false): JSONObject = JSONObject()
        .put("dns", JSONArray(dns))
        .put("has6", has6)
        .put("lan", lan)
        .put("switched", switched)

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
        TsudokuTileService.requestSync(this)
        if (intent?.action == SERVICE_INTERFACE) {
            // Started by Android System Always-on VPN (e.g. at boot).
            HostImpl.startHeadless(applicationContext)
            NetworkMonitor.start(applicationContext)
            VpnBridge.requestAlwaysOnConnect()
        }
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
        TsudokuTileService.requestSync(this)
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
            refreshNotification()
        }
    }

    fun refreshNotification() {
        ensureChannel()
        getSystemService(NotificationManager::class.java)
            ?.notify(NOTIFICATION_ID, buildNotification(currentTitle))
    }

    fun updateUnderlying(network: Network?) {
        if (underlyingSet && network == lastUnderlying) return
        lastUnderlying = network
        underlyingSet = true
        runCatching {
            setUnderlyingNetworks(if (network != null) arrayOf(network) else null)
        }
    }

    fun openTun(
        mtu: Int,
        addresses: List<String>,
        dns: List<String>,
        routes: List<String>,
        appMode: String,
        apps: List<String>,
    ): Int {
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

        if (appMode == "only" && apps.isNotEmpty()) {
            var added = 0
            for (pkg in apps) {
                if (pkg == packageName) continue
                if (runCatching { b.addAllowedApplication(pkg) }.isSuccess) {
                    added++
                }
            }
            if (added == 0) {
                throw PluginFailure("Apps", if (VpnUiState.zh) "所选分应用代理软件均未安装" else "None of the selected apps are installed")
            }
        } else {
            // The app's own sockets, the core's, reach the network beside the TUN.
            b.addDisallowedApplication(packageName)
            if (appMode == "bypass") {
                for (pkg in apps) {
                    if (pkg != packageName) {
                        runCatching { b.addDisallowedApplication(pkg) }
                    }
                }
            }
        }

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
        TsudokuTileService.requestSync(this)
        @Suppress("DEPRECATION")
        stopForeground(true)
        stopSelf()
    }

    private fun ensureChannel() {
        val nm = getSystemService(NotificationManager::class.java) ?: return
        val name = if (VpnUiState.zh) "VPN 服务" else "VPN"
        val ch = NotificationChannel(CHANNEL_ID, name, NotificationManager.IMPORTANCE_LOW).apply {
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
        val zh = VpnUiState.zh
        val nodeLabel = VpnUiState.node.ifEmpty { title }
        val statusPrefix = when (VpnUiState.phase) {
            "starting" -> if (zh) "正在连接" else "Connecting"
            else -> if (zh) "已连接" else "Connected"
        }
        val body = if (nodeLabel.isNotEmpty() && nodeLabel != "tsudoku") "$statusPrefix · $nodeLabel" else statusPrefix
        val stopLabel = if (zh) "断开" else "Disconnect"

        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(StatusGlyph.compat(this))
            .setContentTitle("tsudoku")
            .setContentText(body)
            .setContentIntent(open)
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .setShowWhen(false)
            .setForegroundServiceBehavior(NotificationCompat.FOREGROUND_SERVICE_IMMEDIATE)
            .setCategory(NotificationCompat.CATEGORY_SERVICE)
            .addAction(0, stopLabel, disconnect)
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

/** Quick Settings tile allowing one-tap VPN toggle directly from Android's pull-down shade. */
class TsudokuTileService : TileService() {
    override fun onStartListening() {
        super.onStartListening()
        syncTile()
    }

    override fun onClick() {
        super.onClick()
        if (isLocked) {
            unlockAndRun { handleTap() }
        } else {
            handleTap()
        }
    }

    private fun handleTap() {
        val active = TsudokuVpnService.instance != null || VpnUiState.phase != "idle"
        if (!active && (VpnService.prepare(this) != null || (VpnUiState.synced && !VpnUiState.hasNode))) {
            openApp()
            return
        }
        HostImpl.startHeadless(applicationContext)
        NetworkMonitor.start(applicationContext)
        VpnBridge.requestTileToggle()
        qsTile?.let { t ->
            t.state = if (active) Tile.STATE_INACTIVE else Tile.STATE_ACTIVE
            t.updateTile()
        }
    }

    private fun openApp() {
        val intent = Intent(this, MyGoActivity::class.java)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            val pi = PendingIntent.getActivity(
                this,
                2,
                intent,
                PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
            )
            startActivityAndCollapse(pi)
        } else {
            @Suppress("DEPRECATION")
            startActivityAndCollapse(intent)
        }
    }

    private fun syncTile() {
        val t = qsTile ?: return
        val active = TsudokuVpnService.instance != null || VpnUiState.phase == "running" || VpnUiState.phase == "starting"
        val zh = VpnUiState.zh
        t.label = "tsudoku"
        t.icon = StatusGlyph.platform(this)
        t.state = if (active) Tile.STATE_ACTIVE else Tile.STATE_INACTIVE
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            t.subtitle = when {
                VpnUiState.phase == "starting" -> if (zh) "正在连接…" else "Connecting…"
                active && VpnUiState.node.isNotEmpty() -> VpnUiState.node
                active -> if (zh) "已连接" else "Connected"
                VpnUiState.node.isNotEmpty() -> VpnUiState.node
                else -> if (zh) "未连接" else "Offline"
            }
        }
        t.updateTile()
    }

    companion object {
        fun requestSync(ctx: Context) {
            runCatching {
                requestListeningState(ctx.applicationContext, ComponentName(ctx.applicationContext, TsudokuTileService::class.java))
            }
        }
    }
}

/**
 * Smooth asks for the display's fastest mode at the window, which OEM ROMs
 * honour where a surface's vote alone is ignored, and votes for it on the
 * surface even when the switch is not seamless.
 */
internal object Smooth {
    private val hooked = java.util.WeakHashMap<SurfaceView, Boolean>()
    private val watched = java.util.WeakHashMap<Activity, Boolean>()

    private fun best(a: Activity): Display.Mode? {
        val d = (if (Build.VERSION.SDK_INT >= 30) a.display else @Suppress("DEPRECATION") a.windowManager.defaultDisplay) ?: return null
        val cur = d.mode
        return d.supportedModes
            .filter { it.physicalWidth == cur.physicalWidth && it.physicalHeight == cur.physicalHeight }
            .maxByOrNull { it.refreshRate }
    }

    fun apply(a: Activity) {
        best(a)?.let { m ->
            val lp = a.window.attributes
            if (lp.preferredDisplayModeId != m.modeId) {
                lp.preferredDisplayModeId = m.modeId
                a.window.attributes = lp
            }
        }
        val decor = a.window.decorView
        if (watched.put(a, true) == null) {
            decor.viewTreeObserver.addOnGlobalLayoutListener { walk(decor, a) } // mygo adds its surface later
        }
        walk(decor, a)
    }

    private fun walk(v: View, a: Activity) {
        if (v is SurfaceView) {
            if (hooked.put(v, true) == null) hook(v, a)
            return
        }
        if (v is ViewGroup) for (i in 0 until v.childCount) walk(v.getChildAt(i), a)
    }

    private fun vote(h: SurfaceHolder, a: Activity) {
        if (Build.VERSION.SDK_INT < 31 || !h.surface.isValid) return
        val hz = best(a)?.refreshRate ?: return
        runCatching { h.surface.setFrameRate(hz, Surface.FRAME_RATE_COMPATIBILITY_DEFAULT, Surface.CHANGE_FRAME_RATE_ALWAYS) }
    }

    private fun hook(sv: SurfaceView, a: Activity) {
        sv.holder.addCallback(object : SurfaceHolder.Callback {
            override fun surfaceCreated(h: SurfaceHolder) {}
            override fun surfaceChanged(h: SurfaceHolder, f: Int, w: Int, ht: Int) = vote(h, a)
            override fun surfaceDestroyed(h: SurfaceHolder) {}
        })
        vote(sv.holder, a)
    }
}
