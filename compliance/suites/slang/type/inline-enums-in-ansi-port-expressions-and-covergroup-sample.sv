
module m(input .a(b[$bits(enum logic [1:1] { P1 = 1'b1 }) + int'(P1):0]), input int c);
    logic [3:0] b;
    localparam int q = int'(P1);

    covergroup cg with function sample(enum logic [1:0] { S0, S1 } x);
        coverpoint x {
            bins b = {S1};
        }
    endgroup

    cg g = new;
endmodule
