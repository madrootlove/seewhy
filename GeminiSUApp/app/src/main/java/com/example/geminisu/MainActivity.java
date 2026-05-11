package com.example.geminisu;

import android.app.Activity;
import android.os.Bundle;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import java.io.File;
import java.io.FileWriter;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.UUID;

public class MainActivity extends Activity {
    private WebView webView;
    private String token;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_main);

        File tokenFile = new File(getFilesDir(), "token.txt");
        if (tokenFile.exists()) {
            try {
                token = new String(Files.readAllBytes(Paths.get(tokenFile.getAbsolutePath()))).trim();
            } catch (IOException e) {
                e.printStackTrace();
            }
        }

        if (token == null || token.isEmpty()) {
            token = UUID.randomUUID().toString();
            try {
                FileWriter writer = new FileWriter(tokenFile);
                writer.write(token);
                writer.close();
            } catch (IOException e) {
                e.printStackTrace();
            }
        }

        webView = findViewById(R.id.webview);
        WebSettings webSettings = webView.getSettings();
        webSettings.setJavaScriptEnabled(true);
        webView.setWebViewClient(new WebViewClient());

        webView.loadUrl("http://127.0.0.1:5000/?token=" + token);
    }

    @Override
    public void onBackPressed() {
        if (webView.canGoBack()) {
            webView.goBack();
        } else {
            super.onBackPressed();
        }
    }
}
