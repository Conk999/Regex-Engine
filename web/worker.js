const go = new Go();
onmessage = async ({ data }) => {
  try {
    if (typeof data === 'string') {
      const raw = atob(data);
      let bytes = new Uint8Array(raw.length);
      for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i);
      if (bytes[0] === 0x1f && bytes[1] === 0x8b) {
        if (typeof DecompressionStream === 'undefined') {
          throw new Error('This browser needs DecompressionStream support. Please update your browser.');
        }
        const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'));
        bytes = new Uint8Array(await new Response(stream).arrayBuffer());
      }
      const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
      await go.run(instance);
    } else {
      postMessage({ id: data.id, res: visualize(data.pattern, data.input) });
    }
  } catch (error) {
    postMessage({ id: data?.id, error: String(error) });
  }
};
