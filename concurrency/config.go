package concurrency

import "time"

// Admission selects how submissions behave when bounded admission is unavailable.
type Admission string

const (
	// AdmissionBlock selects the admission block state or policy value; see its type for semantics.
	AdmissionBlock Admission = "block"
	// AdmissionReject selects the admission reject state or policy value; see its type for semantics.
	AdmissionReject Admission = "reject"
)

// Ordering selects scheduling order within the bounded concurrency pool.
type Ordering string

const (
	// OrderingUnordered selects the ordering unordered state or policy value; see its type for semantics.
	OrderingUnordered Ordering = "unordered"
	// OrderingPerKey selects the ordering per key state or policy value; see its type for semantics.
	OrderingPerKey Ordering = "per_key"
)

// KeyFailurePolicy selects how a failed keyed task affects subsequent work for that key.
type KeyFailurePolicy string

const (
	// KeyFailureContinue selects the key failure continue state or policy value; see its type for semantics.
	KeyFailureContinue KeyFailurePolicy = "continue"
	// KeyFailureCancelPending selects the key failure cancel pending state or policy value; see its type for semantics.
	KeyFailureCancelPending KeyFailurePolicy = "cancel_pending"
)

// ShutdownMode selects the pool shutdown policy for queued and running work.
type ShutdownMode string

const (
	// ShutdownDrain selects the shutdown drain state or policy value; see its type for semantics.
	ShutdownDrain ShutdownMode = "drain"
	// ShutdownCancel selects the shutdown cancel state or policy value; see its type for semantics.
	ShutdownCancel ShutdownMode = "cancel"
)

// State identifies a breaker state without exposing mutable internals.
type State string

const (
	// StateSucceeded selects the state succeeded state or policy value; see its type for semantics.
	StateSucceeded State = "succeeded"
	// StateFailed selects the state failed state or policy value; see its type for semantics.
	StateFailed State = "failed"
	// StateCanceled selects the state canceled state or policy value; see its type for semantics.
	StateCanceled State = "canceled"
)

// PoolConfig sets explicit worker, queue, ordering and shutdown policies for a pool.
type PoolConfig struct {
	// Workers bounds concurrent workers.
	Workers int `json:"workers" yaml:"workers" mapstructure:"workers"`
	// QueueCapacity bounds queue capacity under the enclosing configuration contract.
	QueueCapacity int `json:"queue_capacity" yaml:"queue_capacity" mapstructure:"queue_capacity"`
	// Admission supplies admission for PoolConfig; the enclosing type defines validation and ownership.
	Admission Admission `json:"admission" yaml:"admission" mapstructure:"admission"`
	// AdmissionTimeout sets the admission timeout duration; validation and zero semantics follow the enclosing configuration.
	AdmissionTimeout time.Duration `json:"admission_timeout" yaml:"admission_timeout" mapstructure:"admission_timeout"`
	// TaskTimeout sets the task timeout duration; validation and zero semantics follow the enclosing configuration.
	TaskTimeout time.Duration `json:"task_timeout" yaml:"task_timeout" mapstructure:"task_timeout"`
	// Ordering supplies ordering for PoolConfig; the enclosing type defines validation and ownership.
	Ordering Ordering `json:"ordering" yaml:"ordering" mapstructure:"ordering"`
	// MaxActiveKeys bounds active keys under the enclosing configuration contract.
	MaxActiveKeys int `json:"max_active_keys" yaml:"max_active_keys" mapstructure:"max_active_keys"`
	// PerKeyCapacity bounds per key capacity under the enclosing configuration contract.
	PerKeyCapacity int `json:"per_key_capacity" yaml:"per_key_capacity" mapstructure:"per_key_capacity"`
	// KeyFailure supplies key failure for PoolConfig; the enclosing type defines validation and ownership.
	KeyFailure KeyFailurePolicy `json:"key_failure" yaml:"key_failure" mapstructure:"key_failure"`
	// MaxJobWeight bounds job weight under the enclosing configuration contract.
	MaxJobWeight int64 `json:"max_job_weight" yaml:"max_job_weight" mapstructure:"max_job_weight"`
	// MaxInFlightWeight bounds in flight weight under the enclosing configuration contract.
	MaxInFlightWeight int64 `json:"max_in_flight_weight" yaml:"max_in_flight_weight" mapstructure:"max_in_flight_weight"`
}

// DefaultPoolConfig returns the documented pool limits and policies as a new configuration value.
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{Workers: 1, Admission: AdmissionBlock, Ordering: OrderingUnordered, MaxJobWeight: 1, MaxInFlightWeight: 1}
}

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (c PoolConfig) Validate() error {
	switch {
	case c.Workers <= 0:
		return invalid("workers", "must be positive")
	case c.QueueCapacity < 0:
		return invalid("queue_capacity", "must be nonnegative")
	case c.Admission != AdmissionBlock && c.Admission != AdmissionReject:
		return invalid("admission", "must be block or reject")
	case c.AdmissionTimeout < 0:
		return invalid("admission_timeout", "must be nonnegative")
	case c.TaskTimeout < 0:
		return invalid("task_timeout", "must be nonnegative")
	case c.MaxJobWeight <= 0:
		return invalid("max_job_weight", "must be positive")
	case c.MaxInFlightWeight < c.MaxJobWeight:
		return invalid("max_in_flight_weight", "must cover max_job_weight")
	}
	switch c.Ordering {
	case OrderingUnordered:
		if c.MaxActiveKeys != 0 || c.PerKeyCapacity != 0 || c.KeyFailure != "" {
			return invalid("ordering", "unordered forbids key settings")
		}
	case OrderingPerKey:
		if c.MaxActiveKeys <= 0 {
			return invalid("max_active_keys", "must be positive")
		}
		if c.PerKeyCapacity <= 0 {
			return invalid("per_key_capacity", "must be positive")
		}
		if c.KeyFailure != KeyFailureContinue && c.KeyFailure != KeyFailureCancelPending {
			return invalid("key_failure", "must be continue or cancel_pending")
		}
	default:
		return invalid("ordering", "must be unordered or per_key")
	}
	return nil
}
