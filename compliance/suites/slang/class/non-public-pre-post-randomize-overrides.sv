
class item;
    protected function void pre_randomize();
    endfunction

    extern local function void post_randomize();
endclass

function void item::post_randomize();
endfunction

class bad;
    protected function int pre_randomize();
    endfunction
endclass

module top;
    item transaction;
    initial begin
        transaction = new;
        void'(transaction.randomize());
    end
endmodule
