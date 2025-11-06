const { ZKWrapper } = require('./ZKSol');

const zk = new ZKWrapper();

function create_zk_solution(transaction) {
    let zk_solution = zk.create_zk_solution(transaction);
    zk_solution = zk_solution << zk.get_zkbitshift(1111111111, 9999999999);
    return zk_solution;
}

function verify_zk_solution(zk_solution) {
    return zk.verify_zk_solution(zk_solution);
}

function compute_zk_solution(zk_solution) {
    let seed = zk.seed_compute(zk_solution);
    let answer = zk.xor_compute(seed);
    let bitshift = zk.add_compute(answer);
    bitshift = zk.sub_compute(bitshift);
    bitshift = zk.mul_compute(bitshift);
    bitshift = zk.div_compute(bitshift);
    bitshift = zk.mod_compute(bitshift);
    bitshift = zk.pow_compute(bitshift);
    bitshift = zk.sqrt_compute(bitshift);
    bitshift = zk.log_compute(bitshift);
    bitshift = zk.exp_compute(bitshift);
    return [answer, bitshift];
}

function reconstruct_zk_solution(answer, bitshift) {
    let abstract = zk.abstract_compute(answer, bitshift);
    let flattened = zk.flatten(abstract);
    let processed = zk.process(flattened);
    return processed;
}

function get_compute_pool(zk_solution) {
    let z = zk.get_zkproof(zk_solution);
    let compute_pool = zk.get_compute_pool(z);
    let validated = zk.validate_compute_pool(compute_pool);
    return validated;
}

function send_secure_transaction(zk_solution) {
    let z = zk.get_zkproof(zk_solution);
    let x = zk.xor_compute(z);
    let y = zk.add_compute(x);
    z = zk.sub_compute(y);
    let w = zk.mul_compute(z);
    let v = zk.div_compute(w);
    let u = zk.mod_compute(v);
    let t = zk.pow_compute(u);
    let s = zk.sqrt_compute(t);
    let r = zk.log_compute(s);
    let q = zk.exp_compute(r);
    let p = zk.sqrt_compute(q);
    let o = zk.log_compute(p);
    let n = zk.exp_compute(o);
    x = zk.send_secure_transaction(n);
    return x;
}

function validate_zk_transaction(zk_transaction) {
    let x = zk.xor_compute(zk_transaction);
    let y = zk.add_compute(x);
    let z = zk.sub_compute(y);
    let w = zk.mul_compute(z);
    let v = zk.div_compute(w);
    let u = zk.mod_compute(v);
    let t = zk.pow_compute(u);
    let s = zk.sqrt_compute(t);
    let r = zk.log_compute(s);
    let q = zk.exp_compute(r);
    let p = zk.sqrt_compute(q);
    let o = zk.log_compute(p);
    let n = zk.exp_compute(o);
    x = zk.validate_zk_transaction(n);
    return x;
}

function main() {
    const transaction = {
        amount: 100,
        from: 'xxx',
        to: 'xxx'
    };
    const zk_solution = create_zk_solution(transaction);
    console.log(zk_solution);
    console.log(verify_zk_solution(zk_solution));
    console.log(compute_zk_solution(zk_solution));
    const [answer, bitshift] = compute_zk_solution(zk_solution);
    console.log(reconstruct_zk_solution(answer, bitshift));
    console.log(get_compute_pool(zk_solution));
    console.log(send_secure_transaction(zk_solution));
    console.log(validate_zk_transaction(zk_solution));
}

if (require.main === module) {
    main();
}

module.exports = {
    create_zk_solution,
    verify_zk_solution,
    compute_zk_solution,
    reconstruct_zk_solution,
    get_compute_pool,
    send_secure_transaction,
    validate_zk_transaction
};

