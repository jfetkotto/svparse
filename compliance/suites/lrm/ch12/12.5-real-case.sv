// lrm: 12.5 27.5
// expect: pass
module top;
  function automatic int f(input real r);
    case (r)
      1: return 1;
      1.5: return 2;
      default: return 3;
    endcase
  endfunction
  localparam int R = f(1.5);
  if (R != 2 || f(1.0) != 1 || f(1.25) != 3) $error("wrong function result");

  case (4'shf)
    4'hf: $error("lost sign");
    -1.0: begin : selected wire b; end
    default: $error("missed real item");
  endcase
  wire check_selection = selected.b;
endmodule
