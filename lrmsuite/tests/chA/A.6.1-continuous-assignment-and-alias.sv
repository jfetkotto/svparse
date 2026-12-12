// lrm: A.6.1
// expect: pass
// Continuous assignments take strengths and delays, and net_alias joins
// nets.
module m;
  wire a, b, c;
  assign a = b;
  assign #1 a = b, c = b;
  assign (strong0, weak1) a = b;
  alias a = b = c;
endmodule
