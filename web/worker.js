const go = new Go();
onmessage = async ({ data }) => {
  try {
    if (typeof data === 'string') {
      const bytes = Uint8Array.from(atob(data), (c) => c.charCodeAt(0));
      const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
      await go.run(instance);
    } else {
      postMessage(visualize(data.pattern, data.input));
    }
  } catch (error) {
    postMessage({ error: String(error) });
  }
};
