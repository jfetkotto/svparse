// lrm: 6.23 6.22.1
// expect: pass
module classify #(type T = byte, int expected = 1);
  function automatic int tag();
    T v;
    case (type(v))
      default: return 0;
      type(int), type(bit signed [7:0]): return 1;
      type(byte): return 2;
      type(real): return 3;
    endcase
  endfunction
  if (tag() != expected) $error("wrong function result");
  case (type(T))
    type(int), type(bit signed [7:0]): if (expected != 1) $error("vector");
    type(byte): $error("second match");
    type(real): if (expected != 3) $error("real");
    default: if (expected != 0) $error("default");
  endcase
endmodule

module top;
  classify a();
  classify #(bit signed [0:7], 0) b();
  classify #(realtime, 3) c();
endmodule
