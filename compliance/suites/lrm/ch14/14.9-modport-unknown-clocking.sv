// lrm: 14.9
// expect: error
// kind: semantic
// error-line: 6
interface bus (input logic clk);
  modport mp (clocking nosuch);
endinterface
