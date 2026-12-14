
module Caller;
    initial $display("%0d", f());
endmodule

module A;
    function automatic int f();
        return 1;
    endfunction
    Caller c();
endmodule

module B;
    function automatic int f(int a);
        return a;
    endfunction
    Caller c();
endmodule

module top;
    A a();
    B b();
endmodule
