export function formatDateToYMD(date) {
  if (!(date instanceof Date)) return "";
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, "0");
  const d = String(date.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

// 最近幾週的標籤（週一到週日），由舊到新，與後端的週計算一致
export function generateWeekLabels(weeks = 5, today = new Date()) {
  const sinceMonday = (today.getDay() + 6) % 7; // 週日算一週的最後一天
  const labels = [];
  for (let i = weeks - 1; i >= 0; i--) {
    const monday = today.getDate() - sinceMonday - i * 7;
    const start = new Date(today.getFullYear(), today.getMonth(), monday);
    const end = new Date(today.getFullYear(), today.getMonth(), monday + 6);
    labels.push(`${formatDateToYMD(start)} ~ ${formatDateToYMD(end)}`);
  }
  return labels;
}

// 最近幾個月的標籤，由舊到新。從 1 號往前推，月底才不會跳月
export function generateMonthLabels(months = 5, today = new Date()) {
  const labels = [];
  for (let i = months - 1; i >= 0; i--) {
    const first = new Date(today.getFullYear(), today.getMonth() - i, 1);
    labels.push(formatDateToYMD(first).slice(0, 7));
  }
  return labels;
}
