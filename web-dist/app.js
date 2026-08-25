const state = document.querySelector("#service-state");
const sources = document.querySelector("#sources");
const metrics = document.querySelector("#metrics");
const quote = document.querySelector("#quote");

async function refresh() {
  try {
    const [ready, sourceResponse, metricResponse] = await Promise.all([
      fetch("/readyz"), fetch("/v1/sources"), fetch("/metrics")
    ]);
    state.textContent = ready.ok ? "Ready" : "Unavailable";
    const items = await sourceResponse.json();
    sources.replaceChildren(...items.map((item) => {
      const row = document.createElement("tr");
      [item.ID, item.Name, item.Exchange, item.Priority, item.Enabled].forEach((value) => {
        const cell = document.createElement("td");
        cell.textContent = String(value ?? "");
        row.append(cell);
      });
      return row;
    }));
    metrics.textContent = await metricResponse.text();
  } catch (error) {
    state.textContent = "Disconnected";
    metrics.textContent = error.message;
  }
}

document.querySelector("#refresh").addEventListener("click", refresh);
document.querySelector("#add-source").addEventListener("click", async () => {
  const id = document.querySelector("#source-id").value.trim();
  const exchange = document.querySelector("#exchange").value.trim();
  if (!id || !exchange) return;
  await fetch("/v1/sources", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ ID: id, Name: id, Exchange: exchange, Priority: 10 }) });
  await refresh();
});
document.querySelector("#lookup").addEventListener("click", async () => {
  const symbol = document.querySelector("#symbol").value.trim();
  if (!symbol) return;
  const response = await fetch(`/v1/quotes/${encodeURIComponent(symbol)}`);
  quote.textContent = response.ok ? JSON.stringify(await response.json(), null, 2) : await response.text();
});
refresh();
