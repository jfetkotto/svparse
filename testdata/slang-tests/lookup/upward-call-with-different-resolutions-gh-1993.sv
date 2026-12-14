
module NoArg;
    function automatic int f();
        return 1;
    endfunction
endmodule

module OneArg;
    function automatic int f(int a);
        return a;
    endfunction
endmodule

module Caller;
    initial $display("%0d", cfg.f());
endmodule

module A;
    NoArg cfg();
    Caller c();
endmodule

module B;
    OneArg cfg();
    Caller c();
endmodule

module top;
    A a();
    B b();
endmodule
