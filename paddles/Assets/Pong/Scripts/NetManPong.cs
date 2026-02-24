using Mirror;
using UnityEngine;

public class NetManPong : NetworkManager
{
    public static NetManPong self { get; private set; }
    public Transform leftRacketSpawn;
    public Transform rightRacketSpawn;
    GameObject ball;
    public override void Awake() {
        base.Awake();
        if (self != null && self != this) {
            Destroy(gameObject);
            return;
        }
        self = this;
    }

    public override void Start() {
       base.Start();
        // if not server, connect to ip:port the will receive from matchmaker
        Application.targetFrameRate = 30;
    }
    public void StartClientNetwork(string address, ushort port)
    {
        networkAddress = address;
        if (Transport.active is PortTransport portTransport)
        {
            // use TryParse in case someone tries to enter non-numeric characters
            portTransport.Port = port;
        }
        StartClient();
    }

    public override void OnServerAddPlayer(NetworkConnectionToClient conn)
    {
        // add player at correct spawn position
        Transform start = numPlayers == 0 ? leftRacketSpawn : rightRacketSpawn;
        GameObject player = Instantiate(playerPrefab, start.position, start.rotation);
        NetworkServer.AddPlayerForConnection(conn, player);

        // spawn ball if two players
        if (numPlayers == 2)
        {
            ball = Instantiate(spawnPrefabs.Find(prefab => prefab.name == "Ball"));
            NetworkServer.Spawn(ball);
        }
    }

    public override void OnServerDisconnect(NetworkConnectionToClient conn)
    {
        // destroy ball
        if (ball != null)
            NetworkServer.Destroy(ball);
        // call base functionality (actually destroys the player)
        base.OnServerDisconnect(conn);
        if (numPlayers <= 0) {
            Debug.LogError("No players connected, but OnServerDisconnect was called. This should not happen.");
            DedicatedServerBootstrap.self.sdk.Shutdown().RunSynchronously();
            return;
        }
    }
}
