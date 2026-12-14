
module a;
    timeunit 1ns;
    timeunit 1ns/1ps;
endmodule

module b;
    timeprecision 1ps;
    timeunit 1ns/1ps;
endmodule

module c;
    timeunit 1ns;
    timeprecision 1ps;
    timeunit 1ns;
    timeprecision 1ps;
endmodule

module d;
    timeunit 1ns/1ps;
    timeunit 1ns/1ps;
    timeprecision 1ps;
endmodule
