
class registry #(type T=int);
    static function type(this) get();
        var static type(this) m_inst;
        if (m_inst == null)
            m_inst = new();
        return m_inst;
    endfunction
endclass

class my_int_registry extends registry #();
    function type(this) other();
    endfunction
endclass
