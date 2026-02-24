using System;
using System.Collections.Generic;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using UnityEngine;
using UnityEngine.Networking;

public class Requests {
    public string method { get; private set; }
    public string base_url { get; private set; }
    public string route { get; private set; }
    public int timeout { get; private set; }
    public string body { get; private set; }
    public string param { get; private set; }
    public string token { get; private set; }
    private GameObject status { get; set; }
    private Action<string, Color?> action { get; set; }
    private Action action1 { get; set; }
    public CancellationTokenSource tokenSource;

    public Dictionary<string, string> headers { get; private set; }
    public Requests(string BaseUrl) {
        base_url = BaseUrl;
        timeout = 30;
        tokenSource = new();
    }
    public Requests(string BaseUrl, int _timeout = 30) {
        base_url = BaseUrl;
        timeout = _timeout;
        tokenSource = new();
    }
    public Requests AddCustomHeader(string key, string value) {
        headers.Add(key, value);
        return this;
    }
    public Requests Get(string route, string param = null, Dictionary<string, string> headers = null) {
        method = "GET";
        this.route = route;
        this.param = param;
        this.headers = headers;
        return this;
    }
    public Requests Post(string route, string param = null, string body = null, Dictionary<string, string> headers = null) {
        method = "POST";
        this.route = route;
        this.param = param;
        this.body = body;
        this.headers = headers;
        return this;
    }
    public Requests WithTimeOut(int seconds) {
        timeout = seconds;
        return this;
    }
    public Requests Patch(string route, string param = null, string body = null, Dictionary<string, string> headers = null) {
        method = "PATCH";
        this.route = route;
        this.param = param;
        this.body = body;
        this.headers = headers;
        return this;
    }
    public Requests WithToken(string token) {
        this.token = token;
        return this;
    }
    public Requests WithErrorAction(Action<string, Color?> action, GameObject status_object) {
        status = status_object;
        this.action = action;
        return this;
    }
    public async Task<T> SendAsyncWithExeption<T>() {
        if (headers == null)
            headers = new Dictionary<string, string>();
        UnityWebRequest req = new UnityWebRequest(
            $"{base_url}{route}{param}",
            method,
            new DownloadHandlerBuffer(),
            new UploadHandlerRaw(Encoding.UTF8.GetBytes("{}"))
        );
        // Set the request headers
        foreach (KeyValuePair<string, string> item in headers) {
            req.SetRequestHeader(item.Key, item.Value);
        }
        if (token != null)
            req.SetRequestHeader("Authorization", $"Bearer {token}");
        req.SetRequestHeader("Content-Type", "application/json");
        req.SetRequestHeader("Accept", "application/json");

        if (body != null) {
            byte[] bodyRaw = Encoding.UTF8.GetBytes(body);
            req.uploadHandler = new UploadHandlerRaw(bodyRaw);
        }
        var opration = req.SendWebRequest();

        while (!opration.isDone) {
            await Task.Yield();
        }

        // If any non-200 status, throw with status and body
        if (req.responseCode != 200) {
            string errorBody = req.downloadHandler != null ? req.downloadHandler.text : req.error;
            long status = req.responseCode;
            action?.Invoke(req.error ?? errorBody, Color.red);
            throw new RequestException(status, errorBody, $"Request failed with status {status}: {errorBody}");
        } else {
            T res = default;
            try {
                // Try using Newtonsoft.Json first (handles properties, uint, interfaces better)
                try {
                    res = Newtonsoft.Json.JsonConvert.DeserializeObject<T>(req.downloadHandler.text);
                } catch {
                    // Fallback to Unity's JsonUtility for Unity-serializable types
                    res = JsonUtility.FromJson<T>(req.downloadHandler.text);
                }
            } catch (Exception ex) {
                action?.Invoke(ex.Message, Color.red);
                throw new RequestException(-1, req.downloadHandler.text, $"Failed to parse response: {ex.Message}");
            }
            if (tokenSource.IsCancellationRequested) {
                action?.Invoke("Task cancelled", Color.red);
                throw new RequestException(-1, string.Empty, "Task cancelled");
            }
            return res;
        }
    }
    public async Task SendAsync() {
        if (headers == null)
            headers = new Dictionary<string, string>();
        UnityWebRequest req = new UnityWebRequest(
            $"{base_url}{route}{param}",
            method,
            new DownloadHandlerBuffer(),
            new UploadHandlerRaw(Encoding.UTF8.GetBytes("{}"))
        );
        req.timeout = timeout;
        // Set the request headers
        foreach (KeyValuePair<string, string> item in headers) {
            req.SetRequestHeader(item.Key, item.Value);
        }
        if (token != null)
            req.SetRequestHeader("Authorization", $"Bearer {token}");
        req.SetRequestHeader("Content-Type", "application/json");
        req.SetRequestHeader("Accept", "application/json");

        if (body != null) {
            byte[] bodyRaw = Encoding.UTF8.GetBytes(body);
            req.uploadHandler = new UploadHandlerRaw(bodyRaw);
        }
        var opration = req.SendWebRequest();

        while (!opration.isDone) {
            await Task.Yield();
        }

        // If any non-200 status, throw with status and body
        if (req.responseCode != 200) {
            string errorBody = req.downloadHandler != null ? req.downloadHandler.text : req.error;
            long status = req.responseCode;
            action?.Invoke(req.error ?? errorBody, Color.red);
            return;
        } else {
            if (tokenSource.IsCancellationRequested) {
                action?.Invoke("Task cancelled", Color.red);
                return;
            }
            return;
        }
    }
    public async Task<T> SendAsync<T>() {
        if (headers == null)
            headers = new Dictionary<string, string>();
        UnityWebRequest req = new UnityWebRequest(
            $"{base_url}{route}{param}",
            method,
            new DownloadHandlerBuffer(),
            new UploadHandlerRaw(Encoding.UTF8.GetBytes("{}"))
        );
        req.timeout = timeout;
        // Set the request headers
        foreach (KeyValuePair<string, string> item in headers) {
            req.SetRequestHeader(item.Key, item.Value);
        }
        if (token != null)
            req.SetRequestHeader("Authorization", $"Bearer {token}");
        req.SetRequestHeader("Content-Type", "application/json");
        req.SetRequestHeader("Accept", "application/json");

        if (body != null) {
            byte[] bodyRaw = Encoding.UTF8.GetBytes(body);
            req.uploadHandler = new UploadHandlerRaw(bodyRaw);
        }
        var opration = req.SendWebRequest();

        while (!opration.isDone) {
            await Task.Yield();
        }

        // If any non-200 status, throw with status and body
        if (req.responseCode != 200) {
            string errorBody = req.downloadHandler != null ? req.downloadHandler.text : req.error;
            long status = req.responseCode;
            action?.Invoke(req.error ?? errorBody, Color.red);
            return default;
        } else {
            T res = default;
            try {
                // Try using Newtonsoft.Json first (handles properties, uint, interfaces better)
                try {
                    res = Newtonsoft.Json.JsonConvert.DeserializeObject<T>(req.downloadHandler.text);
                } catch {
                    // Fallback to Unity's JsonUtility for Unity-serializable types
                    res = JsonUtility.FromJson<T>(req.downloadHandler.text);
                }
            } catch (Exception ex) {
                action?.Invoke(ex.Message, Color.red);
                return res;
            }
            if (tokenSource.IsCancellationRequested) {
                action?.Invoke("Task cancelled", Color.red);
                return res;
            }
            return res;
        }
    }

    // Custom exception carrying HTTP status and response body
    public class RequestException : Exception {
        public long StatusCode { get; }
        public string Body { get; }

        public RequestException(long statusCode, string body, string message = null) : base(message ?? body) {
            StatusCode = statusCode;
            Body = body;
        }
    }
}