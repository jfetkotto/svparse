// lrm: 12.5 13.4.3
// expect: pass
module top;
  logic [7:0] runtime_signal;
  real v;
  localparam int A[2] = '{1, 2};
  function automatic int runtime_only(real r);
    case (r)
      1.5: return 2;
      v: return 3;
      default: return 4;
    endcase
  endfunction
  int result;
  initial result = runtime_only(v);

  function automatic int f(real r);
    localparam real P = 1.5;
    real x = r;
    case (r)
      P: return 2;
      x, r, A.sum() with (item): return 3;
      default: return 4;
    endcase
  endfunction
  if (f(1.5) != 2) $error("wrong item");
  case (1.5)
    1.5: ;
    $bits(runtime_signal), A.sum() with (item): $error("late match");
    default: $error("missed match");
  endcase
endmodule
