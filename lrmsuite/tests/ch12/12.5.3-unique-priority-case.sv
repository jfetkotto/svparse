// lrm: 12.5.3
// expect: pass
module m;
  logic [1:0] s;
  int r;
  initial begin
    unique case (s) 0: r = 0; 1: r = 1; 2: r = 2; 3: r = 3; endcase
    unique0 case (s) 0: r = 0; 1: r = 1; endcase
    priority case (s) 0: r = 0; default: r = 1; endcase
    priority casez (s) 2'b1?: r = 1; 2'b0?: r = 0; endcase
    unique casex (s) 2'b1x: r = 1; default: r = 0; endcase
    unique case (s) inside 0, 1: r = 1; [2:3]: r = 2; endcase
  end
endmodule
