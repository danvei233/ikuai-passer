import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildAccelerateIPPayload,
  buildInstancePayload,
  buildNodeAccelerateIPsPayload,
  buildNodePayload,
  buildRouterPayload,
  buildServicePayload,
} from './adminResources.js'

test('resource update payloads never include server generated ids', () => {
  const source = {
    id: 99,
    name: 'resource',
    router_type: 'level1',
    base_url: 'https://router.local',
    username: 'admin',
    password: 'secret',
    ikuai_router_id: 1,
    line_field: 'wan1',
    display_address: 'speed.example.com',
    port_range_start: 20000,
    port_range_end: 60000,
    default_visible: true,
    host_ip: '10.0.0.2',
    node_id: 2,
    natip: '100.64.0.2',
    instance_id: 3,
    protocol: 'tcp',
    internal_port: 22,
    host_mapped_port: 3022,
    enabled: true,
    visible: true,
    remark: 'test',
  }

  for (const payload of [
    buildRouterPayload(source),
    buildAccelerateIPPayload(source),
    buildNodePayload(source),
    buildInstancePayload(source),
    buildServicePayload(source),
  ]) {
    assert.equal('id' in payload, false)
  }
})

test('node accelerate IP payload only contains relation fields', () => {
  const payload = buildNodeAccelerateIPsPayload([{
    id: 91,
    accelerate_ip_id: 7,
    name: 'Hong Kong',
    enabled: 1,
    visible: 0,
  }])

  assert.deepEqual(payload, {
    items: [{ accelerate_ip_id: 7, enabled: true, visible: false }],
  })
})
