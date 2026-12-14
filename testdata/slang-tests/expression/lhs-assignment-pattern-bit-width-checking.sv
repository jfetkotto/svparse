
function automatic [7:0] f();
    logic [3:0] a, b;
    '{ a, b } = 2'h3;
    return {a, b};
endfunction

typedef logic[1:0] tt[2];
function automatic tt g();
    logic [1:0] a, b;
    int c[2] = '{ 11, 13 };
    '{ a, b } = c;
    return {a, b};
endfunction

function automatic [3:0] h();
    logic [0:0] data[1] = '{1};
    logic [3:0] a;
    '{ a } = data;
    return a;
endfunction

module m;
    localparam p = f();
    localparam q = g();
    localparam r = h();
endmodule
