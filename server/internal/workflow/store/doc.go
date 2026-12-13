// Package store holds the persistence of the workflows: the schema of the
// workflow service and its queries.
//
// A workflow is never read or changed for someone else: every query takes the
// user, except CreateWorkflowVersion, which follows one that does in the same
// transaction.
package store
