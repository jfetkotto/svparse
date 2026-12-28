// lrm: 23.5 23.2.2.1 23.4
// expect: pass
module top;
  extern module i(,);
  module i(.*); $error("i"); endmodule
  extern module j(,);
  module j(.*); endmodule
  j u(,);
endmodule
