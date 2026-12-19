```js
// Must be triggered by a user gesture (e.g., a button click)
document.getElementById('myButton').addEventListener('click', async () => {
  try {
    // Opens the native file picker
    const [fileHandle] = await window.showOpenFilePicker({
      types: [{
        description: 'Text Files',
        accept: { 'text/plain': ['.txt'] },
      }],
    });
    
    // Get the actual File object
    const file = await fileHandle.getFile();
    const contents = await file.text();
    
    console.log(contents);
  } catch (err) {
    // User cancelled the picker or an error occurred
    console.error(err);
  }
});
```