// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 10
interface it; endinterface
program chk; endprogram
module top;
  it b();
endmodule
bind it chk w();
