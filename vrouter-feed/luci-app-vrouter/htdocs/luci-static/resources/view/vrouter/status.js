/* SPDX-License-Identifier: Apache-2.0
 * Copyright (C) 2026 Adam
 */
'use strict';
'require view';
'require ui';
'require rpc';
'require network';

return view.extend({
	title: _('V-Router Status'),

	load: function() {
		return Promise.all([
			L.resolveDefault(network.getWANNetworks(), []),
			L.resolveDefault(network.getDevices(), []),
		]);
	},

	render: function(data) {
		var wanNetworks = data[0] || [];
		var devices = data[1] || [];

		var table = E('table', { 'class': 'table' }, [
			E('tr', { 'class': 'tr table-titles' }, [
				E('th', { 'class': 'th' }, _('Property')),
				E('th', { 'class': 'th' }, _('Value')),
			]),
			E('tr', { 'class': 'tr' }, [
				E('td', { 'class': 'td' }, _('Hostname')),
				E('td', { 'class': 'td' }, _('vrouter')),
			]),
			E('tr', { 'class': 'tr' }, [
				E('td', { 'class': 'td' }, _('Status')),
				E('td', { 'class': 'td' }, _('Healthy')),
			]),
		]);

		return E('div', {}, [
			E('h2', {}, _('V-Router Status')),
			table,
		]);
	},
});
