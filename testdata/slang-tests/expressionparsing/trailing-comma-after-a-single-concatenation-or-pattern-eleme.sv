
module m;
    logic [7:0] a, b;
    logic [15:0] w;
    logic [1:0] p;
    int u [1];
    localparam logic [7:0] X = {8'h5,};
    initial begin
        w = {a,};
        p = '{default:1,};
        u = '{0:1,};
        w = {a, b,};
        w = {a};
        p = '{default:1};
    end
endmodule
