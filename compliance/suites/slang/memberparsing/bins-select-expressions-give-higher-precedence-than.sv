
module m;
    int a, b;
    covergroup cg;
        ca: coverpoint a;
        cb: coverpoint b;
        cross ca, cb {
            bins s1 = binsof(ca) intersect {0} || binsof(cb) intersect {0} && binsof(ca) intersect {1};
            bins s2 = binsof(ca) && binsof(cb) || binsof(ca) && binsof(cb);
        }
    endgroup
endmodule
