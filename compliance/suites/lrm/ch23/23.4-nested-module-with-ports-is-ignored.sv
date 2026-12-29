// lrm: 23.4
// expect: pass
// Nested modules with ports that nothing instantiates are ignored.
module top;
  module ansi (input logic a);
    $error("ignored");
  endmodule
  module older (a);
    input a;
    $error("ignored");
  endmodule
endmodule
