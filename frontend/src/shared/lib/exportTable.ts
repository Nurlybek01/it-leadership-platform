// Экспорт таблицы в CSV и XLSX. Всё происходит в браузере, сервер не нужен.

export type CellValue = string | number | null
export type Table = { header: string[]; rows: CellValue[][] }

function download(blob: Blob, fileName: string) {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = fileName
  document.body.append(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

// Имя файла без символов, недопустимых в Windows.
export const safeFileName = (name: string) => name.replace(/[\\/:*?"<>|]+/g, '_').trim() || 'report'

const csvCell = (value: CellValue) => {
  if (value === null) return ''
  // Десятичная запятая и «;» как разделитель — так CSV корректно открывается в русской версии Excel.
  const text = typeof value === 'number' ? String(value).replace('.', ',') : value
  // Ячейка, начинающаяся с = + - @, в Excel исполняется как формула: экранируем.
  const safe = typeof value === 'string' && /^[=+\-@\t\r]/.test(text) ? `'${text}` : text
  return /[";\n\r]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe
}

export function downloadCsv(table: Table, baseName: string) {
  const lines = [table.header, ...table.rows].map((row) => row.map(csvCell).join(';'))
  // BOM нужен, чтобы Excel определил UTF-8 и не испортил кириллицу.
  const blob = new Blob(['\uFEFF' + lines.join('\r\n')], { type: 'text/csv;charset=utf-8' })
  download(blob, `${safeFileName(baseName)}.csv`)
}

export async function downloadXlsx(table: Table, baseName: string, sheetName = 'Отчёт') {
  // Библиотека подгружается только при экспорте, чтобы не утяжелять основной бандл.
  const { default: writeXlsxFile } = await import('write-excel-file/browser')
  const header = table.header.map((value) => ({ value, fontWeight: 'bold' as const }))
  const blob = await writeXlsxFile(
    [{ sheet: sheetName.slice(0, 31), data: [header, ...table.rows] }],
  ).toBlob()
  download(blob, `${safeFileName(baseName)}.xlsx`)
}
