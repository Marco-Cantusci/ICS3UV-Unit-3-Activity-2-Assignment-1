/*
 * @author Marco Cantusci
 * @verion 1.0.0
 * @date 2025-11-14
 * @fileoverview Rounding specific numbers.
 */

const number1: number = 8.5467;
const number2: number = 9.6382;
const number3: number = 18.5146;
const number4: number = 125.496;

console.log(`${number1.toFixed(3).padStart(10)}`);
console.log(`${number2.toFixed(5).padStart(8)}`);
console.log(`${number3.toFixed(1).padStart(6)}`);
console.log(`${number4.toFixed(1).padStart(3)}`);

console.log('\nDone.')
