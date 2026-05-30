import request from './index'

export function getTableInfo(tableId: string) {
  return request.get<any, any>(`/tables/${tableId}`)
}
