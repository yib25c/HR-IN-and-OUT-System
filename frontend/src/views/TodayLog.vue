<template>
  <v-app>
    <SideBar>
      <v-container>
        <v-card title="Today Record" flat>
          <v-table>
            <thead>
              <tr>
                <th
                  v-for="header in headers"
                  :key="header.value"
                  class="text-center"
                  style="background-color: #f5f5f5"
                >
                  {{ header.text }}
                </th>
              </tr>

              <tr></tr>
            </thead>

            <tbody>
              <tr
                v-for="item in todayRecord"
                :key="item.name"
                class="text-center"
              >
                <td>{{ item.date }}</td>
                <td>{{ item.name }}</td>
                <td>{{ item.ClockInTime }}</td>
                <td>{{ item.ClockOutTime }}</td>
                <td>{{ item.ClockInGate }}</td>
                <td>{{ item.ClockOutGate }}</td>
                <td>
                  <StatusCard :content="item.status" />
                </td>
              </tr>
            </tbody>
          </v-table>
        </v-card>
        <v-spacer></v-spacer>
        <v-card title="History Records" flat>
          <v-row align="center" class="mb-6">
            <v-col cols="auto">
              <v-card elevation="0" class="datepicker-container">
                <VueDatePicker
                  v-model="Startdate"
                  class="custom-datepicker"
                  teleport="body"
                  ref="startDatePicker"
                  type="date"
                  :enable-time-picker="false"
                />
              </v-card>
            </v-col>
            <v-col cols="auto">to</v-col>
            <v-col cols="auto">
              <v-card elevation="0" class="datepicker-container">
                <VueDatePicker
                  v-model="Enddate"
                  class="custom-datepicker"
                  teleport="body"
                  ref="endDatePicker"
                  :enable-time-picker="false"
                />
              </v-card>
            </v-col>
            <v-btn prepend-icon="mdi-magnify" @click="fetchPeriodTime">
              Search
            </v-btn>
          </v-row>
          <DataTable :headers="headers" :items="records" />
        </v-card>
        <div class="export">
          <ExportButton @click="exportAsCSV"> Export as CSV </ExportButton>
          <ExportButton @click="exportAsPDF"> Export as PDF </ExportButton>
        </div>
      </v-container>
    </SideBar>
  </v-app>
</template>

<script setup>
import api from "@/api";
import { formatDateToYMD } from "@/periods";
import { computed, onMounted, ref } from "vue";
import DataTable from "../components/DataTable.vue";
import ExportButton from "../components/ExportButton.vue";
import SideBar from "../components/SideBar.vue";
import StatusCard from "../components/StatusCard.vue";

const todayRecord = ref([]);
const records = ref([]);

const userID = localStorage.getItem("userID");

const Startdate = ref(new Date());
const Enddate = ref(new Date());

const formattedStartDate = computed(() => formatDateToYMD(Startdate.value));
const formattedEndDate = computed(() => formatDateToYMD(Enddate.value));

const headers = [
  { text: "Date", value: "date" },
  { text: "Name", value: "name" },
  { text: "ClockInTime", value: "ClockInTime" },
  { text: "ClockOutTime", value: "ClockOutTime" },
  { text: "ClockInGate", value: "ClockInGate" },
  { text: "ClockOutGate", value: "ClockOutGate" },
  { text: "Status", value: "status" },
];

async function fetchTodayRecords() {
  try {
    const response = await api.get(`/report/myRecords/${userID}`);
    if (response.data?.date) {
      todayRecord.value = [
        {
          date: response.data.date,
          name: response.data.name,
          ClockInTime: response.data.clock_in_time,
          ClockOutTime: response.data.clock_out_time,
          ClockInGate: response.data.clock_in_gate,
          ClockOutGate: response.data.clock_out_gate,
          status: response.data.status,
        },
      ];
    }
  } catch (error) {
    console.error("取得今日紀錄錯誤", error);
  }
}

async function fetchHistoryRecords() {
  try {
    const response = await api.get(`/report/historyRecords/${userID}`);
    if (response && Array.isArray(response.data)) {
      records.value = response.data.map((item) => ({
        date: item.date,
        name: item.name,
        ClockInTime: item.clock_in_time,
        ClockOutTime: item.clock_out_time,
        ClockInGate: item.clock_in_gate,
        ClockOutGate: item.clock_out_gate,
        status: item.status,
      }));
    }
  } catch (error) {
    console.error("取得今日紀錄錯誤", error);
  }
}

async function fetchPeriodTime() {
  try {
    const response = await api.get(
      `/report/historyRecords/${userID}/${formattedStartDate.value}/${formattedEndDate.value}`
    );
    if (response && Array.isArray(response.data)) {
      records.value = response.data.map((item) => ({
        date: item.date,
        name: item.name,
        ClockInTime: item.clock_in_time,
        ClockOutTime: item.clock_out_time,
        ClockInGate: item.clock_in_gate,
        ClockOutGate: item.clock_out_gate,
        status: item.status,
      }));
    }
  } catch (error) {
    console.error("取得今日紀錄錯誤", error);
  }
}

function downloadFile(url, filename) {
  api
    .get(url, {
      responseType: "blob",
    })
    .then((response) => {
      const blob = new Blob([response.data]);
      const link = document.createElement("a");
      link.href = URL.createObjectURL(blob);
      link.download = filename;
      link.click();
      URL.revokeObjectURL(link.href);
    })
    .catch((error) => {
      console.error("❌ 匯出失敗", error.response?.data || error.message);
    });
}

function exportAsCSV() {
  if (!formattedStartDate.value || !formattedEndDate.value) return;

  const url = `/report/historyExportCSV/${userID}/${formattedStartDate.value}/${formattedEndDate.value}`;
  downloadFile(
    url,
    `Summary_${formattedStartDate.value}_${formattedEndDate.value}.csv`
  );
}

function exportAsPDF() {
  if (!formattedStartDate.value || !formattedEndDate.value) return;

  const url = `/report/historyExportPDF/${userID}/${formattedStartDate.value}/${formattedEndDate.value}`;
  downloadFile(
    url,
    `Summary_${formattedStartDate.value}_${formattedEndDate.value}.pdf`
  );
}

onMounted(() => {
  fetchTodayRecords();
  fetchHistoryRecords();
});
</script>

<style scoped>
.export {
  display: flex;
  gap: 10px;
  justify-content: end;
  margin-top: 20px;
}
text {
  color: black;
}
h2 {
  margin: 10px auto;
  font-size: 30px;
}

.login-page {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-top: 0px;
}
.centered-input {
  max-width: 500px;
  width: 100%;
  margin: 0 auto;
}
</style>
