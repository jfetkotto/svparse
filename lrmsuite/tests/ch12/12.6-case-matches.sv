// lrm: 12.6 12.6.1
// expect: pass
module m;
  typedef union tagged { void None; int Some; } o_t;
  o_t o;
  int r;
  initial begin
    case (o) matches
      tagged None: r = 0;
      tagged Some .v: r = v;
    endcase
    case (o) matches
      tagged Some .v &&& (v > 2): r = 1;
      default: r = 0;
    endcase
  end
endmodule
