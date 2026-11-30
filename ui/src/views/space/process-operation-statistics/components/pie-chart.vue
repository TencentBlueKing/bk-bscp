<template>
  <div ref="canvasRef" class="pie-canvas"></div>
</template>

<script setup lang="ts">
  import { ref, onMounted, onBeforeUnmount, watch } from 'vue';
  import { Pie } from '@antv/g2plot';
  import type { IPieDatum } from '../../../../types/process-operation-statistics';

  const props = defineProps<{
    data: IPieDatum[];
  }>();

  let piePlot: Pie | undefined;
  const canvasRef = ref<HTMLElement>();

  const initChart = () => {
    if (!canvasRef.value) return;
    piePlot = new Pie(canvasRef.value, {
      data: props.data.map((item) => ({ ...item })),
      angleField: 'value',
      colorField: 'name',
      radius: 0.85,
      autoFit: true,
      label: false,
      state: {
        active: {
          style: {
            stroke: '#fff',
            lineWidth: 2,
          },
        },
      },
      interactions: [{ type: 'legend-active' }],
      tooltip: {
        showTitle: false,
        showMarkers: false,
        itemTpl: '<li class="g2-tooltip-list-item" data-index={index}><span class="g2-tooltip-name">{name}</span></li>',
        fields: ['value'],
        customItems: (originalItems) => {
          if (!originalItems?.length) return originalItems;
          const datum = (originalItems[0].data || {}) as IPieDatum;
          const total = props.data.reduce((sum, item) => sum + item.value, 0);
          const percent = total > 0 ? (Number(datum.value ?? 0) / total) * 100 : 0;
          return [
            {
              ...originalItems[0],
              name: `${datum.name}：${datum.value}（${percent.toFixed(1)}%）`,
              value: '',
            },
          ];
        },
      },
      legend: {
        position: 'bottom',
        layout: 'horizontal',
        flipPage: false,
        radio: false,
      },
    });
    piePlot.render();
  };

  watch(
    () => props.data,
    (value) => {
      piePlot?.changeData(value.map((item) => ({ ...item })));
    },
  );

  onMounted(initChart);
  onBeforeUnmount(() => {
    piePlot?.destroy();
    piePlot = undefined;
  });
</script>

<style scoped lang="scss">
  .pie-canvas {
    height: 210px;
    width: 100%;
  }
</style>
