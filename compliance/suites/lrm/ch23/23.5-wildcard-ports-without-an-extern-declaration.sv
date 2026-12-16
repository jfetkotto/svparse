// lrm: 23.5
// expect: error
// kind: semantic
// error-line: 6
// (.*) takes the ports of an extern declaration, which has to exist.
module m(.*);
  input a;
  output b;
endmodule
