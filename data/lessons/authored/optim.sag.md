# O estimador SAG

O SAG mantém a mesma tabela que o SAGA, mas usa a média da tabela como direção, com uma entrada atualizada por passo. É o membro mais antigo e mais simples da família.

## A regra da média

A cada passo, sorteia-se um índice, substitui-se o gradiente armazenado nesse índice e usa-se a média da tabela como direção. A média muda em um termo por passo, então é mantida com uma soma corrente.

## Viés no início

A tabela começa vazia ou zerada, então as médias iniciais são viesadas em direção aos valores iniciais. Um remédio comum é uma breve fase de gradiente completo, após a qual a tabela contém gradientes reais para cada amostra.

## Comportamento de convergência

O método converge para um tamanho de passo decrescente sob suavidade e convexidade forte. Com passo constante, ele atinge uma vizinhança cujo raio depende do passo e da dispersão dos gradientes.

Para verificar seu entendimento, atualize uma entrada, espere uma tabela viesada e diminua o passo.

O SAG mostra a ideia central da família: lembrar os gradientes passados das amostras, reutilizá-los e deixar a média carregar o sinal enquanto o ruído se cancela na média.
