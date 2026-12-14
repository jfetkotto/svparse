
class B;
    task bt; endtask
endclass

class K extends B;
    task t; endtask
    function void f; endfunction
    int v;
endclass

class K3;
    K k;
    covergroup cg @@(end k.t);
    endgroup
    function new; cg = new; endfunction
endclass

module m;
    K k;
    covergroup cg1 @@(begin k.f or end k.bt);
    endgroup
    covergroup cg2 @@(begin k.v);
    endgroup
endmodule
