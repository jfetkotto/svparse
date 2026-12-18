
typedef logic [$ clog2:0] clearing_lfsr_perm_t;
function aes_sb_out_mask_prd_concat;
sb_out_mask_prd [ $ clog2 () ' ( RomSize ) ] ;
endfunction
