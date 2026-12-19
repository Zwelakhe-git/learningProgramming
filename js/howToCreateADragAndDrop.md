```js
const dropZone = document.getElementById('drop-zone');

dropZone.addEventListener('dragover', (e) => {
  e.preventDefault(); // Necessary to allow dropping
});

dropZone.addEventListener('drop', (e) => {
  e.preventDefault();
  const file = e.dataTransfer.files[0];
  
  if (file) {
    console.log(file.name);
    // You can now read the file with FileReader or file.text()
  }
});
```