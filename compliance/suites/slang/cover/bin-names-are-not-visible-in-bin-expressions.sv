
module top;
    typedef enum bit [1:0] {ResetSt, IdleSt, RunSt} st_e;
    st_e s, t;
    logic clk;
    covergroup cg @(posedge clk);
        cp: coverpoint s {
            bins IdleSt = {IdleSt};
            bins again = {IdleSt};
            bins arcs[] = (IdleSt => RunSt);
        }
        cq: coverpoint t;
        cx: cross cp, cq {
            bins RunSt = binsof(cp.IdleSt) intersect {RunSt};
            bins other = binsof(cq) intersect {RunSt};
        }
    endgroup
    cg c = new;
endmodule
