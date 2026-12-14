
localparam int a = 1;

module m;
    localparam int p1 = a;
    localparam int p2 = b;
    localparam int p3 = $unit::b;
    initial f();
endmodule

interface I;
    localparam int p4 = c;
endinterface

program P;
    localparam int p5 = $unit::c;
endprogram

localparam int b = 2;
localparam int c = 3;

task f;
endtask
