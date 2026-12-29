// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 10
interface it; endinterface
module chk; endmodule
module top;
  it b();
endmodule
bind it : top.b chk w();
