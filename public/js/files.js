export async function readImages(input) {
  const files = Array.from(input.files || []);
  return Promise.all(files.map(readFileAsDataURL));
}

export function renderThumbs(container, dataURLs) {
  container.innerHTML = "";
  for (const url of dataURLs) {
    const image = document.createElement("img");
    image.src = url;
    image.alt = "";
    container.appendChild(image);
  }
}

function readFileAsDataURL(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(reader.error);
    reader.onload = () => resolve(reader.result);
    reader.readAsDataURL(file);
  });
}

