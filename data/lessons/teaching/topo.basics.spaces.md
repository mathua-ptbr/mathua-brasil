# Espaços topológicos

## O que é uma topologia

Uma topologia é uma família escolhida de subconjuntos declarados abertos. Ela deve conter o conjunto vazio e o espaço todo, e deve ser fechada sob uniões arbitrárias e interseções finitas. Esses três requisitos constituem toda a definição, e toda construção posterior em topologia os respeita.

A definição é deliberadamente enxuta. Ela não menciona distância, ângulos ou ordem, de modo que o mesmo conjunto pode carregar muitas topologias diferentes. Uma topologia mais grosseira tem menos conjuntos abertos e torna a continuidade mais fácil de obter; uma topologia mais fina tem mais conjuntos abertos e torna mais fácil separar pontos.

A comparação com um espaço métrico é útil. Todo espaço métrico carrega sua topologia métrica, cujos conjuntos abertos são uniões de bolas abertas, mas um espaço topológico não precisa vir de nenhuma métrica. Essa generalidade é o que permite que os mesmos argumentos se apliquem a espaços de funções, espaços quocientes e variedades algébricas.

## Comparando topologias

Duas topologias sobre o mesmo conjunto são comparadas por inclusão. Se todo conjunto aberto em uma topologia é aberto na outra, a primeira é mais grosseira e a segunda é mais fina. A topologia discreta é a mais fina possível e a topologia indiscreta é a mais grosseira possível.

A comparação importa porque as propriedades topológicas não são uniformes em relação à grosseria. Compacidade e conexidade tornam-se mais fáceis de satisfazer em uma topologia grosseira, enquanto a propriedade de Hausdorff e a separação tornam-se mais fáceis em uma topologia fina. A continuidade a partir de um domínio fixado é mais fácil em um contradomínio grosseiro e mais difícil em um fino.

Quando um problema pede a topologia mais grosseira que satisfaz uma condição, a resposta costuma ser uma topologia gerada. Começa-se com uma sub-base, fecha-se sob interseções finitas e, em seguida, fecha-se sob uniões arbitrárias. A família resultante é a menor topologia que contém a coleção original, e ela é única.

## Conjuntos abertos na prática

Em um conjunto finito, uma topologia pode ser escrita por completo. A topologia discreta sobre n pontos tem 2 elevado a n conjuntos abertos, a topologia indiscreta tem dois, e existem muitos exemplos intermediários. Contar conjuntos abertos é, portanto, uma maneira concreta de comparar topologias.

A topologia do ponto particular fixa um ponto p e declara um conjunto aberto quando ele é vazio ou contém p. A topologia do ponto excluído declara um conjunto aberto quando ele é o espaço todo ou omite p. Ambas são topologias legítimas e ambas são úteis como pequenos contraexemplos.

A maioria dos argumentos em topologia geral usa apenas a pertinência a conjuntos abertos. Para provar que um conjunto é aberto, exiba-o como uma união de elementos de uma base ou como a pré-imagem de um conjunto aberto sob uma aplicação contínua. Para provar que ele não é aberto, encontre um ponto sem vizinhança aberta contida no conjunto.
