using System;
using System.Collections.Concurrent;
using UnityEngine;

public class MainThreadDispatcher : MonoBehaviour
{
    private static readonly ConcurrentQueue<Action> queue = new();
    private static MainThreadDispatcher instance;

    public static void Enqueue(Action action)
    {
        if (action == null) return;
        queue.Enqueue(action);
    }

    [RuntimeInitializeOnLoadMethod(RuntimeInitializeLoadType.BeforeSceneLoad)]
    static void Initialize()
    {
        if (instance != null) return;

        var go = new GameObject("MainThreadDispatcher");
        instance = go.AddComponent<MainThreadDispatcher>();
        DontDestroyOnLoad(go);
    }

    void Update()
    {
        while (queue.TryDequeue(out var action))
        {
            action.Invoke();
        }
    }
}
