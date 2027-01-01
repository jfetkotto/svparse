// lrm: 11.3.4 11.4.3
// expect: pass
module top;
  localparam int n = 8, z = 0;
  localparam integer quotient = n / z, remainder = n % z, sum = n / z + n;
  localparam int converted = n / z + n;
  function automatic integer rem_plus(int divisor);
    return n % divisor + n;
  endfunction

  if (quotient !== 'x || remainder !== 'x) $error("zero divisor");
  if (sum !== 'x || rem_plus(z) !== 'x) $error("unknown arithmetic");
  if (converted !== 0 || int'(n / z) + n !== n) $error("conversion to int");
  if ({n / z, n % z} !== 64'bx) $error("self-determined results");
  if ((n << (n / z)) !== 'x) $error("unknown shift count");
  if (rem_plus(3) !== 10) $error("nonzero divisor");
endmodule
