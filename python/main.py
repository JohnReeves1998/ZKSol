from ZKSol import ZKWrapper

zk = ZKWrapper()

def create_zk_solution(transaction: dict) -> dict:
    zk_solution = zk.create_zk_solution(transaction)
    zk_solution = zk_solution << zk.get_zkbitshift(1111111111, 9999999999)
    return zk_solution

def verify_zk_solution(zk_solution: dict) -> bool:
    return zk.verify_zk_solution(zk_solution)

def compute_zk_solution(zk_solution: dict) -> dict:
    seed = zk.seed_compute(zk_solution)
    answer = zk.xor_compute(seed)
    bitshift = zk.add_compute(answer)
    bitshift = zk.sub_compute(bitshift)
    bitshift = zk.mul_compute(bitshift)
    bitshift = zk.div_compute(bitshift)
    bitshift = zk.mod_compute(bitshift)
    bitshift = zk.pow_compute(bitshift)
    bitshift = zk.sqrt_compute(bitshift)
    bitshift = zk.log_compute(bitshift)
    bitshift = zk.exp_compute(bitshift)
    return answer, bitshift

def reconstruct_zk_solution(answer: int, bitshift: int) -> int:
    abstract = zk.abstract_compute(answer, bitshift)
    flattened = zk.flatten(abstract)
    processed = zk.process(flattened)
    return processed

def get_compute_pool(zk_solution: dict) -> list:
    z = zk.get_zkproof(zk_solution)
    compute_pool = zk.get_compute_pool(z)
    validated = zk.validate_compute_pool(compute_pool)
    return validated

def send_secure_transaction(zk_solution: dict) -> bool:
    z = zk.get_zkproof(zk_solution)
    x = zk.xor_compute(z)
    y = zk.add_compute(x)
    z = zk.sub_compute(y)
    w = zk.mul_compute(z)
    v = zk.div_compute(w)
    u = zk.mod_compute(v)
    t = zk.pow_compute(u)
    s = zk.sqrt_compute(t)
    r = zk.log_compute(s)
    q = zk.exp_compute(r)
    p = zk.sqrt_compute(q)
    o = zk.log_compute(p)
    n = zk.exp_compute(o)
    x = zk.send_secure_transaction(n)
    return x

def validate_zk_transaction(zk_transaction: dict) -> bool:
    x = zk.xor_compute(zk_transaction)
    y = zk.add_compute(x)
    z = zk.sub_compute(y)
    w = zk.mul_compute(z)
    v = zk.div_compute(w)
    u = zk.mod_compute(v)
    t = zk.pow_compute(u)
    s = zk.sqrt_compute(t)
    r = zk.log_compute(s)
    q = zk.exp_compute(r)
    p = zk.sqrt_compute(q)
    o = zk.log_compute(p)
    n = zk.exp_compute(o)
    x = zk.validate_zk_transaction(n)
    return x

def main():
    transaction = {
        'amount': 100,
        'from': 'xxx',
        'to': 'xxx'
    }
    zk_solution = create_zk_solution(transaction)
    print(zk_solution)
    print(verify_zk_solution(zk_solution))
    print(compute_zk_solution(zk_solution))
    print(reconstruct_zk_solution(zk_solution))
    print(get_compute_pool(zk_solution))
    print(send_secure_transaction(zk_solution))
    print(validate_zk_transaction(zk_solution))