
typedef struct { real r; logic b; } S;
function automatic S res(input S drivers[]);
    return drivers[0];
endfunction
nettype S udn with res;

module m;
    S s, sa[2];
    udn x1, x2, x3, x4, xa[2];
    wire w;
    assign #(1,2) x1 = s;
    assign #(1,2,3) x2 = s;
    assign #(1,2) xa = sa;
    assign #1 x3 = s;
    assign #(1:2:3) x4 = s;
    assign #(1,2) w = 1'b1;
endmodule
