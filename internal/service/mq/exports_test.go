// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mq

// Exports for use in tests only.
var (
	ResourceBroker        = resourceBroker
	ResourceConfiguration = resourceConfiguration

	CanonicalXML                  = canonicalXML
	DiffBrokerUsers               = diffBrokerUsers
	DropUnmanagedReplicationUsers = dropUnmanagedReplicationUsers
	FindBrokerByID                = findBrokerByID
	FindConfigurationByID         = findConfigurationByID
	FlattenResourceShareARNs      = flattenResourceShareARNs
	FlattenUsers                  = flattenUsers
	NormalizeEngineVersion        = normalizeEngineVersion

	SharedResourcesUnavailableInPartition = sharedResourcesUnavailableInPartition
	SortBrokerInstanceEndpoints           = sortBrokerInstanceEndpoints
	UpdateBrokerUsers                     = updateBrokerUsers
	ValidateBrokerName                    = validateBrokerName
	ValidBrokerPassword                   = validBrokerPassword
	WaitBrokerRebooted                    = waitBrokerRebooted
	WaitBrokerDeleted                     = waitBrokerDeleted
)
