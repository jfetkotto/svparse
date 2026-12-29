// lrm: 6.20.1 23.4
// expect: pass
// A design element with a parameter that has no default is not implicitly
// instantiated.
module top;
  module value #(parameter int P) ();
    $error("not implicitly instantiated");
  endmodule
  module kind #(parameter type T) ();
    $error("not implicitly instantiated");
  endmodule
endmodule
