import { Call, Events } from "./wails/runtime.js";
const service = (method, ...args) => Call.ByName(`main.GreetService.${method}`, ...args);
const show = (id, text) => (document.getElementById(id).textContent = text);

Events.On("greeted", (event) => show("event", `Event: ${event.data.name}`));
document.getElementById("name").value = await service("Recall");
document.getElementById("form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const name = document.getElementById("name").value;
  try {
    show("result", await service("Greet", name));
    await service("Remember", name);
  } catch (error) {
    show("result", error.message);
  }
});
