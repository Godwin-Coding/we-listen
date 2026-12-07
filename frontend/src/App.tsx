import type { HealthMessage } from "./api/health";
import { getHealth } from "./api/health";
import { useEffect, useState } from "react";

function App() {
  const defHealth: HealthMessage = {
    status: "currently no status"
  } 
  const [health, setHealth] = useState<HealthMessage>(defHealth);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);

  useEffect( () => {
    getHealth()
      .then((data) => setHealth(data))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  let message:string
  if (loading) {
    message = "Loading";
  } else if (error) {
    message = error;
  } else {
    message = health.status;
  }

  return (  
  <main>
  <h1>We Listen and We <s>Don't</s> Judge</h1>
  <h2>Health: {message}</h2>
  </main>
)
}

export default App;
