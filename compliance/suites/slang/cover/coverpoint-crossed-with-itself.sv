
module m;
    covergroup cg with function sample(int x);
        cp: coverpoint x;
        cr: cross cp, cp;
    endgroup
endmodule
