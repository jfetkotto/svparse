
module top;
    logic [1:0] mem[0:3];
    logic [1:0] mem2[2][4];
    logic [1:0] notmem;
    wire a, b, c, d, e, f, g, h;
    assign {a, b} = $getpattern(mem[0]);
    assign {c, d} = $getpattern(mem2[1][2]);
    assign {e, f} = $getpattern(notmem);
    assign {g, h} = $getpattern(mem[0] + 1);
endmodule
