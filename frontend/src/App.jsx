import { useEffect, useState } from "react";
import axios from "axios";

export default function App() {
  const [items, setItems] = useState([]);

  useEffect(() => {
    axios.get("http://localhost:8080/items")
      .then(res => setItems(res.data))
      .catch(() => alert("Failed to load items"));
  }, []);

  const addItem = async () => {
    const name = prompt("Item name:");
    const price = prompt("Price:");
    if (!name || !price) return;

    await axios.post("http://localhost:8080/items", {
      name,
      price: Number(price)
    });

    alert("Item added");
  };

  return (
    <div style={{ padding: 20 }}>
      <h1>Shopping Items</h1>
      <button onClick={addItem}>Add Item</button>
      <ul>
        {items.map(i => (
          <li key={i.ID}>{i.Name} - {i.Price}</li>
        ))}
      </ul>
    </div>
  );
}
