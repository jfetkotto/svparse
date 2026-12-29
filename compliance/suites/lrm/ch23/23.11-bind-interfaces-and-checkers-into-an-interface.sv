// lrm: 23.11
// expect: pass
interface it; endinterface
interface i; endinterface
checker c; endchecker
module top;
  it b();
endmodule
bind it i u();
bind it c v();
bind top.b i w();
bind top.b c x();
bind it : top.b i y();
bind it : top.b c z();
