// lrm: 17.4
// expect: error
// kind: semantic
// error-line: 6
// $inferred_clock is allowed only as the whole default value of a port.
checker c (logic a, logic b = $inferred_clock + 1);
endchecker
module top; c u(1'b0); endmodule
