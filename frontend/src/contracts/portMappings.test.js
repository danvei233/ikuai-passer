import test from 'node:test'
import assert from 'node:assert/strict'

import {
  buildAdminMappingCreatePayload,
  buildUserMappingCreatePayload,
  buildUserMappingUpdatePayload,
} from './portMappings.js'

test('admin create payload only contains declared create fields', () => {
  const payload = buildAdminMappingCreatePayload({
    id: 91,
    mapping_id: 92,
    ikuai_rule_id: '7',
    serviceRecordId: 1,
    accelerateIpId: 2,
    protocol: 'tcp',
  })

  assert.deepEqual(payload, {
    service_record_id: 1,
    accelerate_ip_id: 2,
    protocol: 'tcp',
  })
})

test('user create payload cannot inherit a resource id', () => {
  const payload = buildUserMappingCreatePayload({
    id: 91,
    mappingId: 92,
    mapping_id: 93,
    vpsId: 8,
    accelerateIpId: 2,
    sourcePortMappingId: 990,
    name: '  mc  ',
    preferredExternalPort: 45001,
  })

  assert.deepEqual(payload, {
    vps_id: 8,
    accelerate_ip_id: 2,
    source_port_mapping_id: 990,
    name: 'mc',
    preferred_external_port: 45001,
  })
})

test('resource id belongs to the update URL, not the update body', () => {
  const payload = buildUserMappingUpdatePayload({
    mappingId: 92,
    vpsId: 8,
    accelerateIpId: 2,
    sourcePortMappingId: 990,
    externalPort: 45002,
  })

  assert.equal('id' in payload, false)
  assert.equal('mapping_id' in payload, false)
  assert.equal('mappingId' in payload, false)
})
