
class C #(type T);
    typedef T obj_type;
    function obj_type create();
        return obj_type::type_id::create();
    endfunction
endclass
