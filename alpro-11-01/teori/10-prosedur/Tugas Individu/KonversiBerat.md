procedure konversiBerat(in kg:real, in/out gram,ons,pon:real)
{I.S. terdefinisi bilangan riil kg yang menyatakan berat dalam kilogram
 F.S. gram, ons, dan pon berisi hasil konversi dari kg}
algoritma
    gram <- kg * 1000
    ons <- gram / 100
    pon <- gram / 500
endprocedure

program KonversiBerat
kamus
    berat, g, o, p : real
algoritma
    input(berat)
    konversiBerat(berat, g, o, p)
    output(g, "g ", o, " ons ", p, " pon")
endprogram