import { setupWebcoket } from "./ws.js";
const searchForm = document.getElementById("search-form");
const searchInput = document.getElementById("search-input");
const searchButton = document.getElementById("search-btn");
const hints = document.getElementById("hints");
const infoContainer = document.getElementById("info");
function createEntry(key, value) {
    const el = document.createElement("div");
    el.className = "entry";
    const s1 = document.createElement("span");
    s1.textContent = key;
    s1.className = "key";
    const s2 = document.createElement("span");
    s2.textContent = value;
    s2.className = "value";
    el.append(s1, s2);
    return el;
}
function createEntryContainer() {
    const el = document.createElement("div");
    el.className = "map";
    return el;
}
function createArrayContainer() {
    const el = document.createElement("div");
    el.className = "array";
    return el;
}
function Labeled(label, children) {
    const container = document.createElement("details");
    container.className = "labeled";
    const labelElement = document.createElement("summary");
    labelElement.className = "label";
    labelElement.textContent = label;
    const inner = document.createElement("div");
    inner.className = "inner";
    inner.append(...children);
    container.append(labelElement, inner);
    return container;
}
function createInfo(data) {
    const orderObj = createEntryContainer();
    Object.entries(data).forEach(([k, v]) => {
        if (typeof v !== "object")
            orderObj.append(createEntry(k, v.toString()));
    });
    const paymentObj = createEntryContainer();
    Object.entries(data.payment).forEach(([k, v]) => {
        paymentObj.append(createEntry(k, v.toString()));
    });
    const payment = Labeled("Оплата", [paymentObj]);
    const deliveryObj = createEntryContainer();
    Object.entries(data.delivery).forEach(([k, v]) => {
        deliveryObj.append(createEntry(k, v.toString()));
    });
    const delivery = Labeled("Доставка", [deliveryObj]);
    const itemsArray = createArrayContainer();
    data.items.forEach((item) => {
        const obj = createEntryContainer();
        Object.entries(item).forEach(([k, v]) => {
            obj.append(createEntry(k, v.toString()));
        });
        itemsArray.append(obj);
    });
    const items = Labeled("Позиции", [itemsArray]);
    const container = Labeled("Заказ", [orderObj, payment, delivery, items]);
    container.open = true;
    infoContainer.innerHTML = "";
    infoContainer.append(container);
}
let searchController = null;
function search(setId, push = true) {
    if (setId !== undefined)
        searchInput.value = setId;
    if (searchController)
        searchController.abort();
    searchController = new AbortController();
    searchInput.blur();
    const id = searchInput.value.trim();
    console.log(id);
    if (id === "") {
        if (push)
            window.history.pushState({}, "", "/");
        document.title = "Сервис заказов";
        infoContainer.innerHTML = "";
        return;
    }
    fetch(`/order/${id}`, { signal: searchController.signal })
        .then((res) => res.json())
        .then((json) => {
        if (push)
            window.history.pushState({}, "", `/${id}`);
        document.title = `Заказ ${id} | Сервис заказов`;
        if (json.Ok) {
            infoContainer.classList.toggle("fail", false);
            createInfo(json.Value);
        }
        else {
            infoContainer.classList.toggle("fail", true);
            infoContainer.textContent = "Заказ с таким id не найден";
        }
    })
        .catch((err) => {
        if (err instanceof Error && err.name === "AbortError")
            return;
        throw err;
    });
}
searchForm.addEventListener("submit", (e) => {
    e.preventDefault();
    search();
});
searchButton.addEventListener("click", () => search());
setupWebcoket({
    addUuid(value) {
        const option = document.createElement("option");
        option.value = value;
        hints.append(option);
    },
});
function handleURL() {
    const id = window.location.pathname.slice(1);
    console.log(id);
    search(id, false);
}
handleURL();
window.addEventListener("popstate", handleURL);
