```js
document.addEventListener('paste', (e) => {
  const items = e.clipboardData.items;
  for (let item of items) {
    if (item.kind === 'file') {
      const file = item.getAsFile();
      console.log('Pasted file:', file.name);
      // Process the file
      break; // Just grab the first file
    }
  }
});
```