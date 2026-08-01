function positiveInteger(value, field) {
  const number = Number(value)
  if (!Number.isInteger(number) || number <= 0) {
    throw new Error(`${field} 无效`)
  }
  return number
}

function optionalPort(value) {
  if (value === undefined || value === null || value === '') return undefined
  const port = positiveInteger(value, '端口')
  if (port > 65535) throw new Error('端口无效')
  return port
}

export function buildAdminMappingCreatePayload({
  serviceRecordId,
  accelerateIpId,
  protocol,
  preferredExternalPort,
}) {
  const payload = {
    service_record_id: positiveInteger(serviceRecordId, '服务记录'),
    accelerate_ip_id: positiveInteger(accelerateIpId, '加速 IP'),
    protocol,
  }
  const port = optionalPort(preferredExternalPort)
  if (port !== undefined) payload.preferred_external_port = port
  return payload
}

export function buildAdminMappingUpdatePayload({
  serviceRecordId,
  accelerateIpId,
  protocol,
  externalPort,
}) {
  return {
    service_record_id: positiveInteger(serviceRecordId, '服务记录'),
    accelerate_ip_id: positiveInteger(accelerateIpId, '加速 IP'),
    protocol,
    external_port: optionalPort(externalPort),
  }
}

export function buildUserMappingCreatePayload({
  vpsId,
  accelerateIpId,
  sourcePortMappingId,
  name,
  preferredExternalPort,
}) {
  const payload = {
    vps_id: positiveInteger(vpsId, '机器'),
    accelerate_ip_id: positiveInteger(accelerateIpId, '加速出口'),
    source_port_mapping_id: positiveInteger(sourcePortMappingId, '服务记录'),
  }
  const normalizedName = String(name || '').trim()
  if (normalizedName) payload.name = normalizedName
  const port = optionalPort(preferredExternalPort)
  if (port !== undefined) payload.preferred_external_port = port
  return payload
}

export function buildUserMappingUpdatePayload({
  vpsId,
  accelerateIpId,
  sourcePortMappingId,
  name,
  externalPort,
}) {
  const payload = {
    vps_id: positiveInteger(vpsId, '机器'),
    accelerate_ip_id: positiveInteger(accelerateIpId, '加速出口'),
    source_port_mapping_id: positiveInteger(sourcePortMappingId, '服务记录'),
    external_port: optionalPort(externalPort),
  }
  const normalizedName = String(name || '').trim()
  if (normalizedName) payload.name = normalizedName
  return payload
}
