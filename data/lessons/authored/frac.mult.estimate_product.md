# Estimando um produto de frações

Uma estimativa para um produto arredonda cada fator para uma fração de referência antes de multiplicar. Como ambos os fatores ficam entre 0 e 1 em muitos casos, o produto é menor que qualquer um deles.

## O método

Arredonde cada fator para 0, \(\frac{1}{2}\) ou 1, e então multiplique os valores arredondados. Um fator arredondado para cima empurra a estimativa para cima e um fator arredondado para baixo empurra-a para baixo. Quando ambos se movem no mesmo sentido, o erro cresce; quando se movem em sentidos opostos, ele diminui.

## Um produto resolvido

Estime \(\frac{11}{12} \times \frac{5}{8}\). O primeiro fator arredonda para 1 e o segundo para \(\frac{1}{2}\), então a estimativa é \(\frac{1}{2}\). O produto exato é \(\frac{55}{96}\), aproximadamente 0,573, então a estimativa fica abaixo por cerca de 0,073. Um segundo caso é \(\frac{7}{8} \times \frac{5}{6}\), em que ambos os fatores arredondam para 1 e a estimativa é 1, enquanto o produto exato é \(\frac{35}{48}\), aproximadamente 0,729.

## Conferindo o resultado

Cerque o primeiro produto. Um limite inferior é \(\frac{3}{4} \times \frac{1}{2} = \frac{3}{8}\) e um limite superior é \(1 \times \frac{3}{4} = \frac{3}{4}\). O valor exato \(\frac{55}{96}\) fica entre \(\frac{36}{96}\) e \(\frac{72}{96}\), então a estimativa está dentro do intervalo.

Uma estimativa é um tamanho e um intervalo é uma garantia.
