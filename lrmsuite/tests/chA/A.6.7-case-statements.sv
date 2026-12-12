// lrm: A.6.7
// expect: pass
// case, casez and casex, with qualifiers, inside and default items.
module m;
  int a;
  initial begin
    case (a) 1: ; default: ; endcase
    casez (a) 1: ; endcase
    casex (a) 1: ; endcase
    unique case (a) 1: ; endcase
    case (a) inside 1, [2:3]: ; endcase
  end
endmodule
