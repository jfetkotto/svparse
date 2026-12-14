
module m;
    bit clk;
    bit [1:0] i, j, k;
    covergroup cg @(posedge clk);
        cpi: coverpoint i { bins lo = {[0:1]}; bins hi = {[2:3]}; }
        cpj: coverpoint j;
        cpk: coverpoint k { bins lo = {[0:1]}; bins hi = {[2:3]}; }
        crs: cross cpi, cpj {
            bins a = binsof(cpk);
            bins b = binsof(cpk.lo);
            bins c = binsof(cpi) && binsof(cpj);
            bins d = binsof(cpi.lo) intersect {1};
        }
        cross i, j {
            bins e = binsof(i);
            bins f = binsof(cpk) || binsof(j);
        }
    endgroup
endmodule
