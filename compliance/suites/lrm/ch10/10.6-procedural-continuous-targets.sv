// lrm: 10.6.1 10.6.2
// expect: pass
module m #(parameter int P = 1);
  typedef struct packed { logic a, b; } s_t;
  logic x, y;
  logic [3:0] v;
  s_t s;
  wire w;
  wire [3:0] wv;
  wire wa [2];
  initial begin
    assign x = 1;
    assign {x, y} = 2'b10;
    assign v = 4'h5;
    assign s = '0;
    deassign {x, y};
    force v = 4'h1;
    force w = 1;
    force wv[0] = 1;
    force wv[P] = 1;
    force wv[2:1] = 2'b11;
    force wv[P+:2] = 2'b11;
    force wa[1] = 1;
    force {w, wv[3]} = 2'b01;
    release wv[2:1];
    release {w, wv[3]};
  end
endmodule
