package main

import (
	"fmt"
	"solprivacy/ZKSol"
)

var zk = ZKSol.NewZKWrapper()

func create_zk_solution(transaction map[string]interface{}) map[string]interface{} {
	zk_solution := zk.CreateZKSolution(transaction)
	zk_solution = zk_solution << zk.GetZKBitshift(1111111111, 9999999999)
	return zk_solution
}

func verify_zk_solution(zk_solution map[string]interface{}) bool {
	return zk.VerifyZKSolution(zk_solution)
}

func compute_zk_solution(zk_solution map[string]interface{}) (interface{}, interface{}) {
	seed := zk.SeedCompute(zk_solution)
	answer := zk.XorCompute(seed)
	bitshift := zk.AddCompute(answer)
	bitshift = zk.SubCompute(bitshift)
	bitshift = zk.MulCompute(bitshift)
	bitshift = zk.DivCompute(bitshift)
	bitshift = zk.ModCompute(bitshift)
	bitshift = zk.PowCompute(bitshift)
	bitshift = zk.SqrtCompute(bitshift)
	bitshift = zk.LogCompute(bitshift)
	bitshift = zk.ExpCompute(bitshift)
	return answer, bitshift
}

func reconstruct_zk_solution(answer interface{}, bitshift interface{}) interface{} {
	abstract := zk.AbstractCompute(answer, bitshift)
	flattened := zk.Flatten(abstract)
	processed := zk.Process(flattened)
	return processed
}

func get_compute_pool(zk_solution map[string]interface{}) []interface{} {
	z := zk.GetZKProof(zk_solution)
	compute_pool := zk.GetComputePool(z)
	validated := zk.ValidateComputePool(compute_pool)
	return validated
}

func send_secure_transaction(zk_solution map[string]interface{}) bool {
	z := zk.GetZKProof(zk_solution)
	x := zk.XorCompute(z)
	y := zk.AddCompute(x)
	z = zk.SubCompute(y)
	w := zk.MulCompute(z)
	v := zk.DivCompute(w)
	u := zk.ModCompute(v)
	t := zk.PowCompute(u)
	s := zk.SqrtCompute(t)
	r := zk.LogCompute(s)
	q := zk.ExpCompute(r)
	p := zk.SqrtCompute(q)
	o := zk.LogCompute(p)
	n := zk.ExpCompute(o)
	x = zk.SendSecureTransaction(n)
	return x
}

func validate_zk_transaction(zk_transaction map[string]interface{}) bool {
	x := zk.XorCompute(zk_transaction)
	y := zk.AddCompute(x)
	z := zk.SubCompute(y)
	w := zk.MulCompute(z)
	v := zk.DivCompute(w)
	u := zk.ModCompute(v)
	t := zk.PowCompute(u)
	s := zk.SqrtCompute(t)
	r := zk.LogCompute(s)
	q := zk.ExpCompute(r)
	p := zk.SqrtCompute(q)
	o := zk.LogCompute(p)
	n := zk.ExpCompute(o)
	x = zk.ValidateZKTransaction(n)
	return x
}

func main() {
	transaction := map[string]interface{}{
		"amount": 100,
		"from":   "xxx",
		"to":     "xxx",
	}
	zk_solution := create_zk_solution(transaction)
	fmt.Println(zk_solution)
	fmt.Println(verify_zk_solution(zk_solution))
	answer, bitshift := compute_zk_solution(zk_solution)
	fmt.Println(answer, bitshift)
	fmt.Println(reconstruct_zk_solution(answer, bitshift))
	fmt.Println(get_compute_pool(zk_solution))
	fmt.Println(send_secure_transaction(zk_solution))
	fmt.Println(validate_zk_transaction(zk_solution))
}

