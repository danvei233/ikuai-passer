function pick(source, fields) {
  return fields.reduce((payload, field) => {
    payload[field] = source?.[field]
    return payload
  }, {})
}

const ROUTER_FIELDS = ['name', 'router_type', 'base_url', 'username', 'password', 'enabled', 'remark']
const ACCELERATE_IP_FIELDS = [
  'ikuai_router_id',
  'name',
  'line_field',
  'display_address',
  'port_range_start',
  'port_range_end',
  'enabled',
  'default_visible',
  'remark',
]
const NODE_FIELDS = ['name', 'host_ip', 'enabled', 'remark']
const INSTANCE_FIELDS = ['node_id', 'name', 'natip', 'enabled', 'remark']
const SERVICE_FIELDS = ['instance_id', 'name', 'protocol', 'internal_port', 'host_mapped_port', 'enabled', 'remark']

export function buildRouterPayload(source) {
  return pick(source, ROUTER_FIELDS)
}

export function buildAccelerateIPPayload(source) {
  return pick(source, ACCELERATE_IP_FIELDS)
}

export function buildNodePayload(source) {
  return pick(source, NODE_FIELDS)
}

export function buildInstancePayload(source) {
  return pick(source, INSTANCE_FIELDS)
}

export function buildServicePayload(source) {
  return pick(source, SERVICE_FIELDS)
}

export function buildNodeAccelerateIPsPayload(items) {
  return {
    items: (Array.isArray(items) ? items : []).map((item) => ({
      accelerate_ip_id: item?.accelerate_ip_id,
      enabled: Boolean(item?.enabled),
      visible: Boolean(item?.visible),
    })),
  }
}
