
module m;
    int i, j;
    covergroup cg1;
        coverpoint i { bins lo = {[0:3]}; }
        coverpoint j;
        crs: cross i, j {
            bins b = binsof(i) iff (i > 0);
            bins x = binsof(i.lo) intersect {[j:5]};
            bins y = binsof(i) with (i + j < 3);
        }
    endgroup
    covergroup cg2 with function sample(int v, bit b);
        cr: cross v, b { bins w = binsof(v) iff (b); }
    endgroup
    cg1 c1 = new;
    cg2 c2 = new;
endmodule
