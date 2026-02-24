using System;
using System.Net.WebSockets;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using UnityEngine;

public class WebSocketClient : MonoBehaviour
{
    public static WebSocketClient self { get; private set; }
    public static string ServerUrl;
    public static string ServerPort;
    public Action<string> OnMessageReceived;

    public string URI = "ws://localhost:8080/ws";
    private ClientWebSocket ws;
    private CancellationTokenSource cts;
    public long userId;
    void Awake() {
        if (self != null && self != this) {
            Destroy(gameObject);
            return;
        }
        self = this;
        DontDestroyOnLoad(gameObject);
    }

    async void Start()
    {
        userId = GenerateUserId();
        Debug.Log($"Generated userId: {userId}");

        ws = new ClientWebSocket();
        cts = new CancellationTokenSource();

        Uri uri = new Uri($"{URI}?userId={userId}");

        try
        {
            await ws.ConnectAsync(uri, cts.Token);
            Debug.Log("Connected to WebSocket server");

            // Send userId as text
            await SendString(userId.ToString());

            _ = ReceiveLoop();
        }
        catch (Exception e)
        {
            Debug.LogError($"WebSocket error: {e}");
        }
    }

    async Task SendString(string msg)
    {
        byte[] data = Encoding.UTF8.GetBytes(msg);
        await ws.SendAsync(
            new ArraySegment<byte>(data),
            WebSocketMessageType.Text,
            true,
            cts.Token
        );
    }

    async Task ReceiveLoop()
    {
        byte[] buffer = new byte[4096];

        while (ws.State == WebSocketState.Open)
        {
            var result = await ws.ReceiveAsync(
                new ArraySegment<byte>(buffer),
                cts.Token
            );

            if (result.MessageType == WebSocketMessageType.Close)
            {
                await ws.CloseAsync(
                    WebSocketCloseStatus.NormalClosure,
                    "Server closed",
                    CancellationToken.None
                );
                break;
            }

            string message = Encoding.UTF8.GetString(buffer, 0, result.Count);

            // Dispatch safely to main thread
            MainThreadDispatcher.Enqueue(() =>
            {
                OnMessageReceived?.Invoke(message);
            });
        }
    }

    int GenerateUserId()
    {
        return UnityEngine.Random.Range(10000, 99999);
    }

    async void OnDestroy()
    {
        try
        {
            if (ws != null && ws.State == WebSocketState.Open)
            {
                cts.Cancel();
                await ws.CloseAsync(
                    WebSocketCloseStatus.NormalClosure,
                    "Client closing",
                    CancellationToken.None
                );
            }
        }
        catch { }
        finally
        {
            ws?.Dispose();
        }
    }
}
