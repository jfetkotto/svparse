
class C;
    protected static int unsigned _val = 100;
    extern virtual function void set_val(int unsigned new_val = _val);
    virtual function void set_val2(int unsigned new_val = _val);
    endfunction
endclass
function void C::set_val(int unsigned new_val = _val);
endfunction
