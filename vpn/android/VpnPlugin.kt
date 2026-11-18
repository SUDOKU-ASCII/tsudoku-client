package dev.mygo

import android.app.Activity
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.net.VpnService
import android.os.Build
import android.os.Handler
import android.os.Looper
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
        }
    }

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        NetworkMonitor.start(PluginHost.context)
        when (method) {
            "prepare" -> {
                val intent = VpnService.prepare(PluginHost.context)
                if (intent == null) {
                    reply.success(null)
                    return
                }
                PluginHost.startForResult(intent) { code, _ ->
                    if (code == Activity.RESULT_OK) {
                        reply.success(null)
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
                    onReady = { reply.success(null) },
                    onError = { reply.failure(PluginFailure("Service", it)) },
                )
            }
            "open" -> {
                val title = args.optString("title", "tsudoku")
                val mtu = args.optInt("mtu", 9000)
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
                                reply.success(mapOf("fd" to fd))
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
            "protect" -> {
                val fd = args.getInt("fd")
                val svc = TsudokuVpnService.instance
                if (svc == null || !svc.hasTun) {
                    reply.success(null)
                } else if (svc.protect(fd)) {
                    reply.success(null)
                } else {
                    reply.failure(PluginFailure("Protect", "VpnService.protect failed"))
                }
            }
            "stop" -> {
                TsudokuVpnService.stop()
                reply.success(null)
            }
            "network" -> {
                reply.success(NetworkMonitor.snapshot())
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

/** Tracks the active non-VPN underlying network for DNS, IPv6 and LAN reachability. */
internal object NetworkMonitor {
    private var started = false
    private lateinit var cm: ConnectivityManager
    private val networks = LinkedHashSet<Network>()
    var current: Network? = null
        private set
    var dns: List<String> = emptyList()
        private set
    var has6: Boolean = false
        private set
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
                        if (current != network) {
                            current = network
                            publish()
                        }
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

    fun snapshot(): Map<String, Any> = mapOf(
        "dns" to dns,
        "has6" to has6,
        "lan" to lan,
    )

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
    var hasTun: Boolean = false
        private set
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
            hasTun = false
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
        hasTun = false
        PluginHost.emit("vpn", "revoked", null)
        stopVpn()
        super.onRevoke()
    }

    override fun onDestroy() {
        hasTun = false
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
            Intent(this, MyGoActivity::class.java),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        b.setConfigureIntent(openIntent)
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
        hasTun = true
        return pfd.detachFd()
    }

    fun stopVpn() {
        hasTun = false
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
            Intent(this, MyGoActivity::class.java),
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
        private const val ACTION_DISCONNECT = "io.github.sudoku-ascii.tsudoku.DISCONNECT"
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
