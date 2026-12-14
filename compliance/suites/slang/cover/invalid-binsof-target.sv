
module m;
    logic [3:0] a, b;
    covergroup cg;
        x: coverpoint a;
        cross x {
            bins bad = binsof(b);
        }
    endgroup
    cg c1 = new;
endmodule
