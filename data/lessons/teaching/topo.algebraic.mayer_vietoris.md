# A sequência de Mayer-Vietoris

## A sequência exata

Mayer-Vietoris relaciona a homologia de uma união com a homologia de suas partes e de sua interseção. Para conjuntos abertos A e B que cobrem X, existe uma sequência exata longa envolvendo a homologia de A, B e sua interseção.

A sequência é natural e funciona para qualquer teoria de homologia que satisfaça os axiomas de Eilenberg-Steenrod. É a principal ferramenta computacional para dividir um espaço em partes mais simples, e costuma ser mais rápida do que um cálculo celular direto.

A hipótese de que os interiores cobrem X é essencial. Para conjuntos fechados a sequência pode falhar, a menos que o par seja excisivo. Na prática, escolhem-se coberturas abertas ou bons pares para satisfazer a hipótese.

## Homomorfismos de conexão

O homomorfismo de conexão abaixa o grau em uma unidade. Ele mede a falha de um ciclo na interseção em ser uma fronteira em qualquer uma das partes. Sua imagem e seu núcleo são exatamente os termos que corrigem a soma direta ingênua.

A aplicação é definida por uma perseguição de diagrama. Um ciclo na interseção é um ciclo tanto em A quanto em B; se ele é uma fronteira em X, a cadeia que testemunha a fronteira se divide em duas partes, e a diferença é um ciclo na interseção de um grau inferior.

A naturalidade da aplicação de conexão é o que torna Mayer-Vietoris compatível com aplicações de pares. Ela também torna a sequência computável: pode-se perseguir ciclos explícitos pelo diagrama em exemplos pequenos.

## Cálculo da homologia

O toro pode ser decomposto em dois cilindros sobrepostos cuja interseção é dois anéis disjuntos. Mayer-Vietoris então reproduz a homologia do toro sem triangulá-lo, e o mesmo método trata superfícies de gênero mais alto.

A sequência também calcula a homologia de suspensões e de uniões em cunha. Para uma cunha de dois espaços com um ponto em comum, a homologia reduzida é a soma direta da homologia reduzida das partes, e Mayer-Vietoris recupera essa afirmação.

Em cohomologia a sequência corre na direção oposta, e a aplicação de conexão eleva o grau. As duas versões são equivalentes sob coeficientes universais quando o anel de coeficientes é um corpo, mas diferem integralmente na presença de torção.
