using UnityEngine;
using UnityEngine.SceneManagement;
using UnityEngine.UI;

public class MatchScene : MonoBehaviour {
    public string RequestsBaseUrl = "http://192.168.49.2:30080";
    public Button button;
    public string GameScene = "MirrorPongScene";
    public async void StartMatch() {
        // Logic to start the match, e.g., initialize game state, spawn players, etc.
        Debug.Log("Match started!");
        button.interactable = false;
        Requests req = new(RequestsBaseUrl, 10);
        await req.Get("/create/ticket", $"?level=1&id={WebSocketClient.self.userId}")
            .WithTimeOut(10).SendAsync();
        WebSocketClient.self.OnMessageReceived += (msg) => {
            Debug.Log($"Received message for user {WebSocketClient.self.userId}: {msg}");
            // Handle messages from the server, e.g., update game state, spawn players, etc.
            var parts = msg.Split(':');
            if (parts.Length < 2) {
                Debug.LogError($"Invalid message format: {msg}");
                return;
            }
            var address = parts[0];
            var port = parts[1];
            WebSocketClient.ServerUrl = address;
            WebSocketClient.ServerPort = port;
            SceneManager.LoadScene(GameScene);
            SceneManager.sceneLoaded += OnSceneLoaded;
        };
    }
    void OnSceneLoaded(Scene scene, LoadSceneMode mode) {
        if (scene.name == "MirrorPongScene") {
            NetManPong.self.StartClientNetwork(WebSocketClient.ServerUrl, ushort.Parse(WebSocketClient.ServerPort));
        }
        SceneManager.sceneLoaded -= OnSceneLoaded;
    }
    void Update() {
        
    }
}
