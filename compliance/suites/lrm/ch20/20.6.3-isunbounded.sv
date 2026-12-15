// lrm: 20.6.3 20.6
// expect: pass
// $isunbounded is 1 for $ and 0 for any other constant.
module m #(parameter int P = $, parameter int Q = 4);
  if ($isunbounded(P) != 1) $error("P is $");
  if ($isunbounded(Q) != 0) $error("Q is a number");
endmodule
