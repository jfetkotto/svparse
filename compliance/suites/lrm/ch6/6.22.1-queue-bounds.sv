// lrm: 6.22.1 6.23
// expect: pass
module top;
  int a[$:3], b[$:4], c[$];
  if (type(a) != type(b)) $error("different bounds");
  case (type(a))
    type(c): begin : same wire w; end
    default: $error("unbounded queue");
  endcase
endmodule
