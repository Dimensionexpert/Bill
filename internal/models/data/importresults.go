package data

type ImportResult struct {
	BlockInfo           []Block
	ClusterInfo         []Cluster
	SchoolsByCluster    []SchoolsByCluster
	BlockServedAmount   []Amount
	ClusterServedAmount []Amount
	Scope               string
	Section             string
}
