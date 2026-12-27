// lrm: 12.5.4 11.4.13
// expect: pass
module m;
  function automatic int value(logic [3:0] a);
    case (a + 4'h1) inside 5'b1?000: return 1; default: return 3; endcase
  endfunction
  function automatic int range(logic [3:0] a);
    case (a + 4'h1) inside [5'd2:5'd3]: return 1; [5'd15:5'd17]: return 2; default: return 3; endcase
  endfunction
  function automatic int sign(logic signed [3:0] a);
    case (a) inside 8'shff: return 1; default: return 3; endcase
  endfunction
  // 1'bx is no match.
  function automatic int unknown(logic [3:0] a);
    case (a) inside 5'd1: return 1; default: return 3; endcase
  endfunction
  if (value(15) != 1) $error("value");
  if (range(15) != 2) $error("range");
  if (sign(-1) != 1) $error("sign");
  if (unknown(4'b000x) != 3) $error("unknown");
endmodule
