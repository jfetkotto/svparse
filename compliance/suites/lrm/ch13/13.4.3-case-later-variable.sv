// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 10
module top;
  real v;
  function automatic int f(real r);
    case (r)
      1.5: return 2;
      v: return 3;
      default: return 4;
    endcase
  endfunction
  localparam int N = f(1.5);
endmodule
