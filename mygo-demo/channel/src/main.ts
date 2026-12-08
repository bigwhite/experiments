import { Channel } from "mygo-runtime";
import { Shell } from "./mygo";

const output = document.querySelector("#output")!;

const lines = new Channel<string>();
const done = Shell.tail("ping -c 3 example.com", lines);

for await (const line of lines) {
  output.append(line + "\n");
}

await done;