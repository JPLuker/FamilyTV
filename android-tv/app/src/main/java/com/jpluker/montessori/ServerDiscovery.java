package com.jpluker.montessori;

import android.content.Context;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.os.Handler;
import android.os.Looper;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.ArrayDeque;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.function.Consumer;
import org.json.JSONObject;

/** Browse advertised instances and verify the public health endpoint before displaying one. */
final class ServerDiscovery implements NsdManager.DiscoveryListener {
    private final NsdManager manager;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private final Set<String> candidates = new HashSet<>();
    /** For a Montessori computer: the plain address a phone opens on the same Wi-Fi. */
    private final Map<String,String> phoneAddresses = new HashMap<>();
    /** For a Montessori computer: the certificate fingerprint it advertised, checked when its health answered. */
    private final Map<String,String> fingerprints = new HashMap<>();
    private final ArrayDeque<NsdServiceInfo> pending = new ArrayDeque<>();
    private final Consumer<String> found;
    private String local;
    private boolean browsing, resolving, closed;

    ServerDiscovery(Context context, Consumer<String> found) {
        manager=context.getSystemService(NsdManager.class);
        this.found=found;
    }
    void start(String localOrigin) {
        local=localOrigin;
        if(!local.isEmpty()) verify(local);
        try {
            manager.discoverServices("_montessori._tcp.",NsdManager.PROTOCOL_DNS_SD,this);
            browsing=true;
        } catch(RuntimeException ignored) { /* Manual entry remains available. */ }
    }
    public void onServiceFound(NsdServiceInfo service) {
        main.post(()->{if(!closed && pending.size()<12){pending.add(service);resolveNext();}});
    }
    private void resolveNext() {
        if(closed || resolving || pending.isEmpty())return;
        resolving=true;
        try {
            manager.resolveService(pending.remove(),new NsdManager.ResolveListener(){
                public void onResolveFailed(NsdServiceInfo info,int error){main.post(()->{resolving=false;resolveNext();});}
                public void onServiceResolved(NsdServiceInfo info){
                    main.post(()->{
                        resolving=false;
                        byte[] value=info.getAttributes().get("origin");
                        if(!closed && value!=null)verify(new String(value,StandardCharsets.UTF_8),text(info,"fp"),text(info,"web"));
                        resolveNext();
                    });
                }
            });
        } catch(RuntimeException e){resolving=false;}
    }
    private static String text(NsdServiceInfo info,String key){
        byte[] value=info.getAttributes().get(key);
        return value==null?null:new String(value,StandardCharsets.UTF_8);
    }
    /** The address to put in a QR code for a phone, if this is a Montessori computer. */
    String phoneAddress(String origin){return phoneAddresses.get(origin);}
    /** The certificate fingerprint a Montessori computer proved it has, or null. */
    String fingerprint(String origin){return fingerprints.get(origin);}
    private void verify(String value) {verify(value,null,null);}
    // A computer's certificate isn't one the TV trusts, so the advertised
    // fingerprint is used to list it. Trust comes later, from the pairing code.
    private void verify(String value,String fingerprint,String web) {
        String origin=ViewerActivity.origin(value,local);
        if(closed || origin==null || candidates.size()>=12 || !candidates.add(origin))return;
        boolean computer=fingerprint!=null && fingerprint.matches("[0-9a-f]{64}");
        if(web!=null && web.matches("http://(\\d{1,3}\\.){3}\\d{1,3}:\\d{1,5}"))phoneAddresses.put(origin,web);
        worker.execute(()->{
            HttpURLConnection conn=null;
            try {
                conn=(HttpURLConnection)new URL(origin+"/api/health").openConnection();
                if(computer && conn instanceof javax.net.ssl.HttpsURLConnection){
                    javax.net.ssl.HttpsURLConnection secure=(javax.net.ssl.HttpsURLConnection)conn;
                    secure.setSSLSocketFactory(ServerTrust.socketFactory(ServerTrust.pinned(fingerprint)));
                    secure.setHostnameVerifier(ServerTrust.ANY_NAME_FOR_THE_PINNED_CERT);
                }
                conn.setInstanceFollowRedirects(false);
                conn.setConnectTimeout(1400);conn.setReadTimeout(1400);
                if(conn.getResponseCode()!=200)return;
                try(InputStream in=conn.getInputStream()){
                    java.io.ByteArrayOutputStream body=new java.io.ByteArrayOutputStream();
                    byte[] buffer=new byte[256];int count;
                    while((count=in.read(buffer))!=-1){if(body.size()+count>1024)return;body.write(buffer,0,count);}
                    // The health check above only answers through the pinned certificate, so the fingerprint is proven.
                    if("Montessori".equals(new JSONObject(body.toString("UTF-8")).optString("service")))
                        main.post(()->{if(closed)return;if(computer)fingerprints.put(origin,fingerprint);found.accept(origin);});
                }
            }catch(Exception ignored){ /* Stale advertisements and offline hosts are omitted. */ }
            finally{if(conn!=null)conn.disconnect();}
        });
    }
    void close(){
        closed=true;worker.shutdownNow();
        if(browsing)try{manager.stopServiceDiscovery(this);}catch(RuntimeException ignored){}
    }
    public void onDiscoveryStarted(String type){}
    public void onDiscoveryStopped(String type){}
    public void onServiceLost(NsdServiceInfo service){}
    public void onStartDiscoveryFailed(String type,int error){}
    public void onStopDiscoveryFailed(String type,int error){}
}
