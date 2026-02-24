using UnityEngine;
using Agones;

public class DedicatedServerBootstrap : MonoBehaviour
{
    public static DedicatedServerBootstrap self;
    public AgonesSdk sdk;
    void Awake() {
        if (self != null && self != this) {
            Destroy(gameObject);
            return;
        }
        self = this;
    }
    async void Start()
    {
        // If this is a headless build: start Mirror server
        #if UNITY_SERVER
        // Start Mirror server
        // Connect to Agones SDK and signal Ready
        sdk = FindFirstObjectByType<AgonesSdk>(); // add AgonesSdk component to a GameObject in server scene
        
        if (sdk != null)
        {
            bool connected = await sdk.Connect();
            if (connected) {
                await sdk.Ready();
                // optionally start a simple health ping coroutine:
                // InvokeRepeating(nameof(HealthPing), 0f, 5f);
            }
        }
        #endif
    }

}
