// 图表配置文件
export const createBaseConfig = (height, previewMode = true) => ({
  style: {
    fontFamily: 'inherit',
    chart: {
      width: '100%',
      height: height - 20, // 留出一些边距
      backgroundColor: 'transparent',
      padding: {
        top: 10,
        right: 10,
        bottom: 10,
        left: 10
      }
    }
  },
  // 隐藏右上角菜单
  userOptions: {
    show: false
  },
  // 确保图表响应式
  responsive: true,
  // 禁用动画以提升性能
  animation: {
    show: false
  }
})

// 折线图配置
export const createLineChartConfig = (height, previewMode = true, userConfig = {}) => ({
  theme: '',
  debug: false,
  loading: false,
  events: {
    datapointEnter: null,
    datapointLeave: null,
    datapointClick: null
  },
  responsive: true,
  responsiveProportionalSizing: true,
  useCssAnimation: false,
  showTable: false,
  downsample: {
    threshold: 1095
  },
  chart: {
    backgroundColor: previewMode ? 'transparent' : '#F3F4F6',
    color: '#1A1A1A',
    padding: {
      top: 12,
      right: 12,
      bottom: 12,
      left: 12
    },
    grid: {
      stroke: '#C4C4C4',
      showVerticalLines: false,
      showHorizontalLines: false,
      position: 'middle',
      frame: {
        show: false,
        stroke: '#E1E5E8',
        strokeWidth: 2,
        strokeLinecap: 'round',
        strokeLinejoin: 'round',
        strokeDasharray: 0
      },
      labels: {
        show: true,
        color: '#1A1A1A',
        fontSize: 20,
        axis: {
          yLabel: '',
          yLabelOffsetX: 0,
          xLabel: '',
          xLabelOffsetY: 0,
          fontSize: 20
        },
        zeroLine: {
          show: true
        },
        yAxis: {
          commonScaleSteps: 10,
          useIndividualScale: false,
          useNiceScale: true,
          stacked: false,
          gap: 28,
          labelWidth: 40,
          showBaseline: true,
          scaleMin: null,
          scaleMax: null,
          groupColor: null,
          scaleLabelOffsetX: 0,
          scaleValueOffsetX: 0,
          showCrosshairs: true,
          crosshairSize: 6,
          serieNameFormatter: null
        },
        xAxis: {
          showBaseline: true,
          showCrosshairs: true,
          crosshairsAlwaysAtZero: false,
          crosshairSize: 6
        },
        xAxisLabels: {
          color: '#1A1A1A',
          show: true,
          showOnlyFirstAndLast: false,
          values: ['1月', '2月', '3月', '4月', '5月', '6月'],
          datetimeFormatter: {
            enable: false,
            locale: 'en',
            useUTC: false,
            januaryAsYear: false,
            options: {
              year: 'yyyy',
              month: "MMM 'yy",
              day: 'dd MMM',
              hour: 'HH:mm',
              minute: 'HH:mm:ss',
              second: 'HH:mm:ss'
            }
          },
          fontSize: 18,
          yOffset: 0,
          rotation: 0,
          showOnlyAtModulo: false,
          modulo: 12,
          autoRotate: {
            enable: true,
            angle: -30
          }
        }
      }
    },
    comments: {
      show: false,
      showInTooltip: true,
      width: 200,
      offsetX: 0,
      offsetY: 0
    },
    labels: {
      fontSize: 20,
      prefix: '',
      suffix: ''
    },
    legend: {
      show: !previewMode,
      color: '#1A1A1A',
      fontSize: 16,
      position: 'bottom'
    },
    title: {
      show: !previewMode,
      text: 'Title',
      color: '#1A1A1A',
      fontSize: 20,
      bold: true,
      textAlign: 'center',
      paddingLeft: 0,
      paddingRight: 0,
      subtitle: {
        fontSize: 16,
        color: '#565656',
        text: 'Subtitle'
      }
    },
    tooltip: {
      color: '#1A1A1A',
      backgroundColor: '#FFFFFF',
      show: true,
      showValue: true,
      showPercentage: false,
      roundingValue: 0,
      roundingPercentage: 0,
      customFormat: null,
      borderRadius: 4,
      borderColor: '#e1e5e8',
      borderWidth: 1,
      fontSize: 14,
      backgroundOpacity: 30,
      position: 'center',
      offsetY: 24,
      showTimeLabel: true,
      useDefaultTimeFormat: true,
      timeFormat: 'yyyy-MM-dd HH:mm:ss',
      smooth: true,
      smoothForce: 0.18,
      smoothSnapThreshold: 0.25
    },
    userOptions: {
      print: {
        scale: 2,
        orientation: 'auto',
        overflowTolerance: 0.2
      },
      show: false,
      showOnChartHover: false,
      keepStateOnChartLeave: true,
      position: 'right',
      buttons: {
        tooltip: true,
        pdf: true,
        img: true,
        csv: true,
        table: true,
        labels: true,
        stack: true,
        fullscreen: true,
        annotator: true
      },
      buttonTitles: {
        open: 'Open options',
        close: 'Close options',
        tooltip: 'Toggle tooltip',
        pdf: 'Download PDF',
        csv: 'Download CSV',
        img: 'Download PNG',
        table: 'Toggle table',
        labels: 'Toggle labels',
        fullscreen: 'Toggle fullscreen',
        stack: 'Toggle stack mode',
        annotator: 'Toggle annotator'
      }
    },
    line: {
      showTransition: true,
      radius: 4,
      useGradient: true,
      strokeWidth: 2,
      cutNullValues: false,
      interLine: {
        pairs: [],
        colors: [],
        fillOpacity: 0.25
      },
      dot: {
        hideAboveMaxSerieLength: 62,
        useSerieColor: true,
        fill: '#FFFFFF',
        strokeWidth: 0.5
      },
      labels: {
        show: !previewMode,
        offsetY: -12,
        rounding: 0,
        color: '#1A1A1A'
      },
      area: {
        useGradient: true,
        opacity: 30
      },
      tag: {
        followValue: true,
        formatter: null,
        fontSize: 14
      }
    },
    plot: {
      showTransition: true,
      radius: 3,
      useGradient: true,
      dot: {
        useSerieColor: true,
        fill: '#FFFFFF',
        strokeWidth: 0.5
      },
      labels: {
        show: false,
        offsetY: -6,
        rounding: 0,
        color: '#1A1A1A'
      },
      tag: {
        followValue: true,
        formatter: null,
        fontSize: 14
      }
    },
    table: {
      rounding: 0,
      responsiveBreakpoint: 400,
      sparkline: true,
      showSum: true,
      useDialog: false,
      th: {
        backgroundColor: '#F3F4F6',
        color: '#1A1A1A',
        outline: 'none'
      },
      td: {
        backgroundColor: '#F3F4F6',
        color: '#1A1A1A',
        outline: 'none'
      },
      columnNames: {
        period: 'Period',
        total: 'Total'
      }
    }
  },
  ...userConfig
})

// 面积图配置
export const createAreaChartConfig = (height, previewMode = true, userConfig = {}) => ({
  ...userConfig,
  ...createBaseConfig(height, previewMode),
  labels: ['1月', '2月', '3月', '4月', '5月', '6月']
})

// 垂直柱状图配置 (使用VueUiXY组件)
export const createVerticalBarChartConfig = (height, previewMode = true, userConfig = {}) => ({
  theme: '',
  debug: false,
  loading: false,
  events: {
    datapointEnter: null,
    datapointLeave: null,
    datapointClick: null
  },
  responsive: true,
  responsiveProportionalSizing: true,
  useCssAnimation: false,
  showTable: false,
  downsample: {
    threshold: 1095
  },
  chart: {
    backgroundColor: previewMode ? 'transparent' : '#F3F4F6',
    color: '#1A1A1A',
    padding: {
      top: 12,
      right: 12,
      bottom: 12,
      left: 12
    },
    grid: {
      stroke: '#C4C4C4',
      showVerticalLines: false,
      showHorizontalLines: false,
      position: 'middle',
      frame: {
        show: false,
        stroke: '#E1E5E8',
        strokeWidth: 2,
        strokeLinecap: 'round',
        strokeLinejoin: 'round',
        strokeDasharray: 0
      },
      labels: {
        show: true,
        color: '#1A1A1A',
        fontSize: 20,
        axis: {
          yLabel: '',
          yLabelOffsetX: 0,
          xLabel: '',
          xLabelOffsetY: 0,
          fontSize: 20
        },
        zeroLine: {
          show: true
        },
        yAxis: {
          commonScaleSteps: 10,
          useIndividualScale: false,
          useNiceScale: true,
          stacked: false,
          gap: 28,
          labelWidth: 40,
          showBaseline: true,
          scaleMin: null,
          scaleMax: null,
          groupColor: null,
          scaleLabelOffsetX: 0,
          scaleValueOffsetX: 0,
          showCrosshairs: true,
          crosshairSize: 6,
          serieNameFormatter: null
        },
        xAxis: {
          showBaseline: true,
          showCrosshairs: true,
          crosshairsAlwaysAtZero: false,
          crosshairSize: 6
        },
        xAxisLabels: {
          color: '#1A1A1A',
          show: true,
          showOnlyFirstAndLast: false,
          values: ['1月', '2月', '3月', '4月', '5月', '6月'],
          datetimeFormatter: {
            enable: false,
            locale: 'en',
            useUTC: false,
            januaryAsYear: false,
            options: {
              year: 'yyyy',
              month: "MMM 'yy",
              day: 'dd MMM',
              hour: 'HH:mm',
              minute: 'HH:mm:ss',
              second: 'HH:mm:ss'
            }
          },
          fontSize: 18,
          yOffset: 0,
          rotation: 0,
          showOnlyAtModulo: false,
          modulo: 12,
          autoRotate: {
            enable: true,
            angle: -30
          }
        }
      }
    },
    comments: {
      show: false,
      showInTooltip: true,
      width: 200,
      offsetX: 0,
      offsetY: 0
    },
    labels: {
      fontSize: 20,
      prefix: '',
      suffix: ''
    },
    legend: {
      show: !previewMode,
      color: '#1A1A1A',
      fontSize: 16,
      position: 'bottom'
    },
    title: {
      show: !previewMode,
      text: 'Title',
      color: '#1A1A1A',
      fontSize: 20,
      bold: true,
      textAlign: 'center',
      paddingLeft: 0,
      paddingRight: 0,
      subtitle: {
        fontSize: 16,
        color: '#565656',
        text: 'Subtitle'
      }
    },
    tooltip: {
      color: '#1A1A1A',
      backgroundColor: '#FFFFFF',
      show: true,
      showValue: true,
      showPercentage: false,
      roundingValue: 0,
      roundingPercentage: 0,
      customFormat: null,
      borderRadius: 4,
      borderColor: '#e1e5e8',
      borderWidth: 1,
      fontSize: 14,
      backgroundOpacity: 30,
      position: 'center',
      offsetY: 24,
      showTimeLabel: true,
      useDefaultTimeFormat: true,
      timeFormat: 'yyyy-MM-dd HH:mm:ss',
      smooth: true,
      smoothForce: 0.18,
      smoothSnapThreshold: 0.25
    },
    userOptions: {
      print: {
        scale: 2,
        orientation: 'auto',
        overflowTolerance: 0.2
      },
      show: false,
      showOnChartHover: false,
      keepStateOnChartLeave: true,
      position: 'right',
      buttons: {
        tooltip: true,
        pdf: true,
        img: true,
        csv: true,
        table: true,
        labels: true,
        stack: true,
        fullscreen: true,
        annotator: true
      },
      buttonTitles: {
        open: 'Open options',
        close: 'Close options',
        tooltip: 'Toggle tooltip',
        pdf: 'Download PDF',
        csv: 'Download CSV',
        img: 'Download PNG',
        table: 'Toggle table',
        labels: 'Toggle labels',
        fullscreen: 'Toggle fullscreen',
        stack: 'Toggle stack mode',
        annotator: 'Toggle annotator'
      }
    },
    bar: {
      showTransition: true,
      borderRadius: 2,
      useGradient: true,
      periodGap: 0.1,
      border: {
        useSerieColor: false,
        strokeWidth: 1,
        stroke: '#F3F4F6'
      },
      labels: {
        show: !previewMode,
        offsetY: -6,
        rounding: 0,
        color: '#1A1A1A'
      },
      serieName: {
        show: false,
        offsetY: -6,
        useAbbreviation: true,
        useSerieColor: true,
        color: '#1A1A1A',
        bold: false,
        abbreviationSize: 3
      }
    },
    line: {
      showTransition: true,
      radius: 4,
      useGradient: true,
      strokeWidth: 2,
      cutNullValues: false,
      interLine: {
        pairs: [],
        colors: [],
        fillOpacity: 0.25
      },
      dot: {
        hideAboveMaxSerieLength: 62,
        useSerieColor: true,
        fill: '#FFFFFF',
        strokeWidth: 0.5
      },
      labels: {
        show: false,
        offsetY: -12,
        rounding: 0,
        color: '#1A1A1A'
      },
      area: {
        useGradient: true,
        opacity: 30
      },
      tag: {
        followValue: true,
        formatter: null,
        fontSize: 14
      }
    },
    plot: {
      showTransition: true,
      radius: 3,
      useGradient: true,
      dot: {
        useSerieColor: true,
        fill: '#FFFFFF',
        strokeWidth: 0.5
      },
      labels: {
        show: false,
        offsetY: -6,
        rounding: 0,
        color: '#1A1A1A'
      },
      tag: {
        followValue: true,
        formatter: null,
        fontSize: 14
      }
    },
    table: {
      rounding: 0,
      responsiveBreakpoint: 400,
      sparkline: true,
      showSum: true,
      useDialog: false,
      th: {
        backgroundColor: '#F3F4F6',
        color: '#1A1A1A',
        outline: 'none'
      },
      td: {
        backgroundColor: '#F3F4F6',
        color: '#1A1A1A',
        outline: 'none'
      },
      columnNames: {
        period: 'Period',
        total: 'Total'
      }
    }
  },
  ...userConfig
})

// 水平柱状图配置 (使用VueUiHorizontalBar组件)
export const createHorizontalBarChartConfig = (height, previewMode = true, userConfig = {}) => ({
  style: {
    fontFamily: 'inherit',
    chart: {
      width: '100%',
      height: height - 20,
      backgroundColor: previewMode ? 'transparent' : '#F3F4F6',
      padding: {
        top: 10,
        right: 10,
        bottom: 10,
        left: 10
      }
    }
  },
  // 隐藏右上角菜单
  userOptions: {
    show: false
  },
  // 确保图表响应式
  responsive: true,
  // 禁用动画以提升性能
  animation: {
    show: false
  },
  // 水平柱状图特有配置
  bar: {
    borderRadius: 4,
    useGradient: true,
    gap: 0.1
  },
  // 标签配置
  labels: {
    show: !previewMode,
    fontSize: 12,
    color: '#1A1A1A'
  },
  // 图例配置
  legend: {
    show: !previewMode,
    fontSize: 14,
    color: '#1A1A1A',
    position: 'bottom'
  },
  // 标题配置
  title: {
    show: !previewMode,
    text: 'Horizontal Bar Chart',
    fontSize: 16,
    color: '#1A1A1A',
    bold: true
  },
  // 工具提示配置
  tooltip: {
    show: true,
    color: '#1A1A1A',
    backgroundColor: '#FFFFFF',
    fontSize: 12,
    borderRadius: 4
  },
  ...userConfig
})

// 保持向后兼容的柱状图配置 (默认为垂直柱状图)
export const createBarChartConfig = (height, previewMode = true, userConfig = {}) => {
  return createVerticalBarChartConfig(height, previewMode, userConfig)
}

// 饼图配置
export const createPieChartConfig = (height, previewMode = true, userConfig = {}) => ({
  ...userConfig,
  ...createBaseConfig(height, previewMode)
})

// 散点图配置
export const createScatterChartConfig = (height, previewMode = true, userConfig = {}) => ({
  debug: false,
  loading: false,
  downsample: {
    threshold: 1095
  },
  responsive: previewMode ? true : false,
  useCssAnimation: true,
  usePerformanceMode: false,
  style: {
    backgroundColor: previewMode ? 'transparent' : '#F3F4F6',
    color: '#1A1A1A',
    fontFamily: 'inherit',
    layout: {
      height: height,
      width: '100%',
      padding: {
        top: 0,
        right: 0,
        bottom: 0,
        left: 0
      },
      axis: {
        show: true,
        stroke: '#C4C4C4',
        strokeWidth: 1
      },
      marginalBars: {
        show: !previewMode,
        size: 40,
        tranches: 20,
        opacity: 0.5,
        fill: '#2D353C',
        strokeWidth: 0.5,
        offset: 20,
        borderRadius: 2,
        useGradient: true,
        showLines: true,
        linesStrokeWidth: 1,
        highlighter: {
          show: true,
          opacity: 0.1,
          color: '#1A1A1A',
          stroke: '#1A1A1A',
          strokeWidth: 0.5,
          strokeDasharray: 2,
          highlightBothAxes: false
        }
      },
      plots: {
        radius: 3,
        stroke: '#F3F4F6',
        strokeWidth: 0.3,
        opacity: 0.6,
        significance: {
          show: true,
          useDistanceOpacity: false,
          deviationThreshold: 10,
          opacity: 0.3
        },
        deviation: {
          translation: 'deviation',
          roundingValue: 1
        },
        giftWrap: {
          show: false,
          strokeWidth: 1,
          strokeDasharray: 0,
          fillOpacity: 0.2
        },
        selectors: {
          show: true,
          stroke: '#1A1A1A',
          strokeWidth: 0.7,
          strokeDasharray: 0,
          labels: {
            fontSize: 8,
            color: '#1A1A1A',
            rounding: 2,
            bold: false,
            showName: true,
            prefix: '',
            suffix: '',
            x: {
              formatter: null
            },
            y: {
              formatter: null
            }
          },
          markers: {
            radius: 1.5,
            stroke: '#1A1A1A',
            strokeWidth: 0.5,
            fill: '#FFFFFF'
          }
        }
      },
      correlation: {
        show: !previewMode,
        strokeDasharray: 2,
        strokeWidth: 1,
        label: {
          show: true,
          fontSize: 8,
          color: '#1A1A1A',
          bold: true,
          roundingValue: 2,
          useSerieColor: true
        }
      },
      dataLabels: {
        xAxis: {
          name: 'xAxis',
          show: !previewMode,
          fontSize: 8,
          color: '#1A1A1A',
          bold: false,
          roundingValue: 0,
          offsetX: 0,
          offsetY: 0
        },
        yAxis: {
          name: 'yAxis',
          show: !previewMode,
          fontSize: 8,
          color: '#1A1A1A',
          bold: false,
          roundingValue: 0,
          offsetX: 0,
          offsetY: 0
        }
      }
    },
    title: {
      text: previewMode ? '' : 'Scatter Chart',
      color: '#1A1A1A',
      fontSize: 20,
      bold: true,
      textAlign: 'center',
      paddingLeft: 0,
      paddingRight: 0,
      subtitle: {
        color: '#565656',
        text: previewMode ? '' : 'Subtitle',
        fontSize: 16,
        bold: false
      }
    },
    legend: {
      show: !previewMode,
      backgroundColor: '#F3F4F6',
      color: '#1A1A1A',
      fontSize: 12,
      bold: true,
      roundingValue: 0,
      position: 'bottom'
    },
    tooltip: {
      show: true,
      backgroundColor: '#F3F4F6',
      color: '#1A1A1A',
      fontSize: 14,
      roundingValue: 0,
      customFormat: null,
      showShape: true,
      prefix: '',
      suffix: '',
      borderRadius: 4,
      borderColor: '#e1e5e8',
      borderWidth: 1,
      backgroundOpacity: 30,
      position: 'center',
      offsetY: 24,
      smooth: true,
      smoothForce: 0.18,
      smoothSnapThreshold: 0.25
    }
  },
  userOptions: {
    show: !previewMode,
    showOnChartHover: false,
    keepStateOnChartLeave: true,
    position: 'right',
    buttons: {
      tooltip: true,
      pdf: true,
      img: true,
      csv: true,
      table: true,
      fullscreen: true,
      annotator: true
    },
    buttonTitles: {
      open: 'Open options',
      close: 'Close options',
      tooltip: 'Toggle tooltip',
      pdf: 'Download PDF',
      csv: 'Download CSV',
      img: 'Download PNG',
      table: 'Toggle table',
      fullscreen: 'Toggle fullscreen',
      annotator: 'Toggle annotator'
    },
    print: {
      scale: 2,
      orientation: 'auto',
      overflowTolerance: 0.2
    }
  },
  table: {
    show: false,
    useDialog: false,
    responsiveBreakpoint: 400,
    th: {
      backgroundColor: '#F3F4F6',
      color: '#1A1A1A',
      outline: 'none'
    },
    td: {
      backgroundColor: '#F3F4F6',
      color: '#1A1A1A',
      outline: 'none',
      roundingValue: 2,
      roundingAverage: 1
    },
    translations: {
      correlationCoefficient: 'Correlation Coef.',
      nbrPlots: 'Nbr plots',
      average: 'Average',
      series: 'Series'
    }
  },
  ...userConfig
})

// 雷达图配置
export const createRadarChartConfig = (height, previewMode = true, userConfig = {}) => ({
  debug: false,
  loading: false,
  responsive: previewMode ? true : false,
  useCssAnimation: true,
  style: {
    fontFamily: 'inherit',
    chart: {
      backgroundColor: previewMode ? 'transparent' : '#F3F4F6',
      color: '#1A1A1A',
      layout: {
        plots: {
          show: true,
          radius: 2
        },
        outerPolygon: {
          stroke: '#6a6b6a',
          strokeWidth: 1
        },
        dataPolygon: {
          strokeWidth: 1,
          transparent: false,
          opacity: 20,
          useGradient: true
        },
        grid: {
          show: true,
          stroke: '#C4C4C4',
          strokeWidth: 0.5,
          graduations: 5
        },
        labels: {
          dataLabels: {
            show: true,
            fontSize: 12,
            color: '#1A1A1A'
          }
        }
      }
    },
    title: {
      text: previewMode ? '' : 'Radar Chart',
      color: '#1A1A1A',
      fontSize: 20,
      bold: true,
      textAlign: 'center',
      paddingLeft: 0,
      paddingRight: 0,
      subtitle: {
        color: '#565656',
        text: previewMode ? '' : 'Subtitle',
        fontSize: 16,
        bold: false
      }
    },
    tooltip: {
      show: true,
      backgroundColor: '#F3F4F6',
      color: '#1A1A1A',
      fontSize: 14,
      showValue: true,
      showPercentage: true,
      roundingValue: 0,
      roundingPercentage: 0,
      animation: {
        show: true,
        animationFrames: 60
      },
      borderRadius: 4,
      borderColor: '#e1e5e8',
      borderWidth: 1,
      backgroundOpacity: 30,
      position: 'center',
      offsetY: 24,
      smooth: true,
      smoothForce: 0.18,
      smoothSnapThreshold: 0.25
    },
    legend: {
      show: true,
      bold: true,
      backgroundColor: '#F3F4F6',
      color: '#1A1A1A',
      fontSize: 14,
      roundingPercentage: 0,
      position: 'bottom'
    }
  },
  table: {
    show: false,
    useDialog: false,
    responsiveBreakpoint: 400,
    th: {
      backgroundColor: '#F3F4F6',
      color: '#1A1A1A',
      outline: 'none'
    },
    td: {
      backgroundColor: '#F3F4F6',
      color: '#1A1A1A',
      outline: 'none',
      roundingValue: 0,
      roundingPercentage: 0
    }
  },
  userOptions: {
    show: !previewMode,
    showOnChartHover: false,
    keepStateOnChartLeave: true,
    position: 'right',
    buttons: {
      tooltip: true,
      pdf: true,
      img: true,
      csv: true,
      table: true,
      fullscreen: true,
      annotator: true
    },
    buttonTitles: {
      open: 'Open options',
      close: 'Close options',
      tooltip: 'Toggle tooltip',
      pdf: 'Download PDF',
      csv: 'Download CSV',
      img: 'Download PNG',
      table: 'Toggle table',
      fullscreen: 'Toggle fullscreen',
      annotator: 'Toggle annotator'
    },
    print: {
      scale: 2,
      orientation: 'auto',
      overflowTolerance: 0.2
    }
  },
  ...userConfig
})

// 仪表盘配置
export const createGaugeChartConfig = (height, previewMode = true, userConfig = {}) => ({
  ...userConfig,
  ...createBaseConfig(height, previewMode)
})