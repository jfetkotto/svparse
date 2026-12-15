
module top;
    task t; endtask
    logic x, y;

    function void f1(); randsequence() A : { #1; }; endsequence endfunction
    function void f2(); randsequence() A : { t(); }; endsequence endfunction
    final randsequence() A : { #1; }; endsequence
    always_comb randsequence() A : { @(x); }; endsequence

    function void ok1(); fork randsequence() A : { #1; t(); }; endsequence join_none endfunction
    task ok2(); randsequence() A : { #1; t(); }; endsequence endtask
    initial randsequence() A : { #1; t(); }; endsequence
    always_comb randsequence() A : { y = x; }; endsequence
endmodule
