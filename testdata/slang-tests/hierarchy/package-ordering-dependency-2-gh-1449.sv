
package P;
    typedef class C2;

    import uvm_pkg::*;

    class C1 extends uvm_sequence_item;
        function new(string name = "C1");
            super.new(name);
        endfunction

        function void pre_randomize();
            C2 sqr;
        endfunction
    endclass

    class C2 extends uvm_sequencer #(C1);
    endclass
endpackage

package uvm_pkg;
    class uvm_sequence_item;
        function new(string name); endfunction
    endclass

    class uvm_component;
    endclass

    class uvm_sequencer #(type C);
    endclass
endpackage
