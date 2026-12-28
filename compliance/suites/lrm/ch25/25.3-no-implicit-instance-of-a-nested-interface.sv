// lrm: 25.3 23.4
// expect: pass
module top;
  interface bus;
    $error("an interface is never implicitly instantiated");
  endinterface
endmodule
