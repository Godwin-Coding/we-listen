export interface HealthMessage {
    status: string
}

export async function getHealth(): Promise<HealthMessage> {
    const res = await fetch("/api/health")
    if (!res.ok) {
        throw new Error(`failed to retreive health (${res.status})`)
    }
    return res.json()
}
