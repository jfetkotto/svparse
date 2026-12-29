// lrm: 23.2.2.1 23.4
// expect: pass
// inner has two ports, which connect to nothing in it, and other has one: neither is a
// module with no ports, so neither has an implicit instance.
module top;
  module inner (,);
    $error("inner is ignored");
  endmodule
  module other (.a());
    $error("other is ignored");
  endmodule
endmodule
