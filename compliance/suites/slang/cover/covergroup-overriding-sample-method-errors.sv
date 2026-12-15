
module m;
    covergroup cg1 (int x) with function sample(bit a, output int y);
        coverpoint x {
            bins b = {a} iff (a);
        }
    endgroup

    covergroup cg2 with function foo;
    endgroup
endmodule
