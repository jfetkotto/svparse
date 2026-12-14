
module m;

    int i;
    real r;
    struct packed { logic l; } blah;
    logic foo [3];

    always @i;
    always @(i);
    always @((i / 2) or blah, r, (posedge blah or negedge i[0]), edge i[0]);

    always @*;
    always @ *;
    always @(*);
    always @ ( * );

    // warning about constant expr
    localparam int param = 4;
    always @(3);
    always @(posedge 1'(param + 2 / 3));

    // following are invalid
    always @;
    always @(foo or posedge r);
    always @(i iff foo);

    function bar(output o); endfunction
    logic o;
    always @(bar(o));

endmodule
