# O Conjunto de Cantor

## Construindo o conjunto de Cantor

Comece com o intervalo fechado de 0 a 1. Remova o terço médio aberto, deixando dois terços fechados. Remova o terço médio de cada intervalo restante e continue indefinidamente. O conjunto de Cantor é a interseção de todas as etapas. Ele é fechado porque é uma interseção de conjuntos fechados, e é limitado, logo é compacto.

Na etapa n há 2 elevado a n intervalos fechados, cada um de comprimento 3 elevado a menos n. O comprimento total da etapa é, portanto, (2/3)^n, que tende a zero. O conjunto limite não é vazio: os extremos dos intervalos removidos sobrevivem, e muitos outros pontos também sobrevivem.

## O que é removido

O complemento é uma união enumerável de intervalos abertos, então sua medida é a soma dos comprimentos removidos. Após n etapas o total removido é 1 menos (2/3)^n, e no limite o complemento tem medida 1. O conjunto de Cantor, portanto, tem medida zero, ainda que seja não enumerável.

A pertinência pode ser descrita na base três. Um ponto pertence ao conjunto de Cantor exatamente quando possui uma expansão ternária usando apenas os dígitos 0 e 2. Essa descrição por dígitos torna a não enumerabilidade transparente: toda sequência binária corresponde a uma sequência ternária de 0s e 2s, e sequências diferentes dão pontos diferentes.

## Propriedades do que resta

O conjunto de Cantor é não enumerável, tem interior vazio e tem medida zero. É um exemplo padrão que mostra que não enumerável não implica medida positiva e que um conjunto pode ser grande em cardinalidade enquanto pequeno em comprimento. Ele também é totalmente desconexo: entre quaisquer dois de seus pontos há uma lacuna.

O conjunto é autossemelhante, e sua dimensão de Hausdorff é log 2 dividido por log 3, um número entre zero e um. Essa dimensão fracionária captura o modo como o conjunto se situa entre um ponto e um intervalo. O conjunto de Cantor reaparece na análise real como fonte de contraexemplos e como bloco de construção para funções singulares.
