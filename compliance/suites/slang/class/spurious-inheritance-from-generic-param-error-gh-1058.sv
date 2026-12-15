
interface class some_intf;
    pure virtual function void fn1();

    pure virtual function bit fn2();
endclass

virtual class adapter;
    function new(string name="");
    endfunction

    virtual function bit fn2();
        return 1'b1;
    endfunction

    virtual function string get_name();
        return "example";
    endfunction
endclass

virtual class used_class#(
    type extends_class = adapter
)
extends extends_class
implements some_intf;

    function new(string name="");
        super.new(name);
    endfunction

    extern virtual function void fn1();
endclass


function void used_class::fn1();
    bit the_var;
    if(get_name() == "string") begin
        the_var = 1'b1;
    end
endfunction

module top;

endmodule
