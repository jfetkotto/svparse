// lrm: 12.5 12.5.1
// expect: pass
module m;
  // All expressions are as long as the longest, those after the one that
  // matches too, and unsigned if any is.
  function automatic int carry(logic [3:0] a);
    case (a + 4'h1) 4'h0: return 1; 5'd16: return 2; default: return 3; endcase
  endfunction
  function automatic int later(logic [3:0] a);
    case (a + 4'h1) 4'h0: return 1; 8'd99: return 2; default: return 3; endcase
  endfunction
  function automatic int same(logic [3:0] a);
    case (a + 4'h1) 4'h0: return 1; default: return 3; endcase
  endfunction
  function automatic int item(logic [4:0] b, logic [3:0] a);
    case (b) a + 4'h1: return 1; default: return 3; endcase
  endfunction
  function automatic int allsigned(logic signed [3:0] a);
    case (a) 8'shff: return 1; default: return 3; endcase
  endfunction
  function automatic int oneunsigned(logic signed [3:0] a);
    case (a) 8'shff: return 1; 8'h01: return 2; 8'sh0f: return 4; default: return 3; endcase
  endfunction
  function automatic int z(logic [3:0] a);
    casez (a + 4'h1) 5'b1????: return 1; default: return 3; endcase
  endfunction
  function automatic int x(logic [3:0] a);
    casex (a + 4'h1) 5'b1xxxx: return 1; default: return 3; endcase
  endfunction
  if (carry(15) != 2) $error("carry");
  if (later(15) != 3) $error("a later item");
  if (same(15) != 1) $error("no longer item");
  if (item(16, 15) != 1) $error("an item that carries");
  if (allsigned(-1) != 1) $error("all signed");
  if (oneunsigned(-1) != 4) $error("one unsigned");
  if (z(15) != 1) $error("casez");
  if (x(15) != 1) $error("casex");
endmodule
