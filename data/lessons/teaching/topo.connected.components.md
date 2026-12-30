# Componentes conexas

## Componentes como classes de equivalência

Declare dois pontos equivalentes quando algum subconjunto conexo contém ambos. A relação é reflexiva porque um conjunto unitário é conexo, simétrica por definição e transitiva porque a união de dois conjuntos conexos que se intersectam é conexa. As classes de equivalência são as componentes conexas.

Cada componente é conexa, e componentes distintas são separadas. De fato, toda componente é fechada, porque o fecho de um conjunto conexo é conexo. Um espaço é conexo exatamente quando tem uma única componente.

As componentes fornecem uma decomposição canônica de um espaço em partes conexas. A decomposição geralmente não é uma aplicação quociente no sentido ingênuo, mas comporta-se bem para espaços localmente conexos, nos quais as componentes também são abertas.

## Contando componentes

Contar componentes costuma ser mais fácil do que provar a conexidade diretamente. Uma união disjunta de k espaços conexos não vazios tem k componentes. Uma circunferência tem uma componente, duas circunferências disjuntas têm duas, e um espaço com um ponto isolado tem pelo menos uma componente formada apenas por esse ponto.

Remover pontos pode alterar a contagem. A reta real é conexa, mas remover n pontos distintos deixa n mais um intervalos abertos, portanto n mais uma componentes. Remover um intervalo fechado da reta deixa duas componentes ilimitadas.

Os produtos comportam-se de forma previsível quando os fatores são não vazios. O produto de um espaço com k componentes por um espaço com m componentes tem k vezes m componentes, porque um produto é conexo exatamente quando ambos os fatores são conexos.

## Componentes e continuidade

Uma aplicação contínua leva conjuntos conexos em conjuntos conexos, logo leva cada componente em uma única componente do contradomínio. Isso fornece uma condição necessária para a continuidade e uma maneira rápida de descartar aplicações que dividiriam uma componente.

A recíproca é falsa: uma aplicação que preserva componentes não precisa ser contínua. As componentes são um invariante grosseiro, e muitas aplicações diferentes as preservam. Invariantes mais fortes, como componentes por caminhos ou homologia, são necessários quando a contagem de componentes não basta.

Em um espaço localmente conexo, as componentes e as componentes por caminhos coincidem e são abertas. Na curva do topólogo elas não coincidem: o espaço é conexo, mas tem duas componentes por caminhos. Esse exemplo é o alerta padrão contra tratar as duas noções como intercambiáveis.
