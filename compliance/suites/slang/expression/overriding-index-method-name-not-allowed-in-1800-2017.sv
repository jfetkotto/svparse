
function automatic f;
    typedef struct {int index;} idx_type;
    idx_type arr1[4];
    idx_type arr2[$] = arr1.find(item, iter_index) with (item.index != item.iter_index);
endfunction
