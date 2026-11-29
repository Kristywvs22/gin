    // Safely copy the Keys map to avoid data races
    if c.Keys != nil {
        cp.Keys = make(map[string]any, len(c.Keys))
        for k, v := range c.Keys {
            cp.Keys[k] = v
        }
    }
    return &cp
}