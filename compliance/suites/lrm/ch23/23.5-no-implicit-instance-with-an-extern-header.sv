// lrm: 23.5 23.4 6.20.1
// expect: pass
module top;
  extern module i #(parameter int P)();
  module i(.*); $error("i"); endmodule
  extern module j #(parameter type T)();
  module j(.*); T x; $error("j"); endmodule
  extern module k(a);
  module k(.*); input a; $error("k"); endmodule
endmodule
