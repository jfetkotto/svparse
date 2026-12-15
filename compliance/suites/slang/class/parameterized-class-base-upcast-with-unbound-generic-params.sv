
module top;
    class cb_base #(type T = int);
    endclass

    class ev_cls #(type T = int);
        typedef cb_base#(T) cb_type;

        function void add_callback(cb_type cb);
        endfunction

        function void add_direct(cb_base#(T) cb);
        endfunction
    endclass

    class veto_cb extends cb_base#(int);
    endclass

    initial begin
        ev_cls#(int) ev;
        veto_cb cb;
        ev = new;
        cb = new;
        ev.add_callback(cb);
        ev.add_direct(cb);
    end
endmodule
