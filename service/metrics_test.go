// SPDX-FileCopyrightText: 2025 Comcast Cable Communications Management, LLC
// SPDX-License-Identifier: Apache-2.0

package service

import (
	"testing"

	"github.com/rdkcentral/webpa-common/v2/xmetrics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetrics(t *testing.T) {
	var (
		assert  = assert.New(t)
		require = require.New(t)

		r, err = xmetrics.NewRegistry(nil, Metrics)
	)

	require.NoError(err)
	require.NotNil(r)

	assert.NotNil(r.NewCounter(ErrorCount))
	assert.NotNil(r.NewCounter(UpdateCount))
	assert.NotNil(r.NewGauge(InstanceCount))
	assert.NotNil(r.NewGauge(LastErrorTimestamp))
	assert.NotNil(r.NewGauge(LastUpdateTimestamp))
}
