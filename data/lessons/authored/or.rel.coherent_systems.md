# Sistemas de confiabilidade coerentes e funções de estrutura

Um sistema de confiabilidade combina os estados de funcionamento dos componentes em um estado de funcionamento do sistema. Sistemas coerentes são aqueles cuja função de estrutura é monótona: melhorar um componente de falho para funcional não pode transformar um sistema funcional em um sistema falho, um sistema com todos os componentes falhos falha e um sistema com todos os componentes funcionais funciona. As configurações em série e em paralelo são os blocos de construção dos sistemas coerentes, e suas confiabilidades se combinam sob a hipótese de independência.

## Definição e notação

Sejam os componentes indexados por $i = 1, \dots, n$ com estados binários $x_i \in \{0,1\}$, em que $x_i = 1$ significa que o componente $i$ funciona e $x_i = 0$ significa que ele falha. O estado do sistema é dado por uma função de estrutura booleana $\phi(x_1,\dots,x_n) \in \{0,1\}$. O sistema é coerente se $\phi$ é não decrescente em cada coordenada, $\phi(0,\dots,0) = 0$ e $\phi(1,\dots,1) = 1$. Um conjunto de caminho mínimo é um menor conjunto de componentes cujo funcionamento de todos garante o funcionamento do sistema; um conjunto de corte mínimo é um menor conjunto cujo falhar de todos garante a falha do sistema.

As funções de estrutura em série e em paralelo são
$$\phi_{\text{série}}(x) = \prod_{i=1}^{n} x_i, \qquad \phi_{\text{paralelo}}(x) = 1 - \prod_{i=1}^{n}(1 - x_i).$$
Quando os componentes são independentes com probabilidades de funcionamento $p_i$, a confiabilidade do sistema é
$$R_{\text{série}} = \prod_{i=1}^{n} p_i, \qquad R_{\text{paralelo}} = 1 - \prod_{i=1}^{n}(1-p_i).$$
Para um sistema série-paralelo de dois ramos, em que o ramo 1 tem os componentes 1 e 2 em série e o ramo 2 tem o componente 3, a confiabilidade é
$$R = 1 - (1 - p_1 p_2)(1 - p_3).$$
Em porcentagem, uma probabilidade de confiabilidade $R$ corresponde a $100R$ por cento.

## Hipóteses e dedução

As fórmulas de confiabilidade para sistemas combinados supõem que os estados dos componentes são variáveis aleatórias independentes, que cada componente tem uma probabilidade de funcionamento fixa ao longo do período de missão e que as falhas dos componentes são binárias e permanentes dentro do período. A coerência supõe monotonicidade e condições de contorno sobre a função de estrutura; por si só, ela não implica independência nem probabilidades idênticas entre componentes.

Para um sistema em série, o sistema funciona se e somente se todos os componentes funcionam e, pela independência, a probabilidade conjunta é o produto das probabilidades individuais. Seus conjuntos de corte mínimos são os conjuntos unitários: a falha de qualquer um dos componentes basta para fazer o sistema falhar. Seu único conjunto de caminho mínimo é o conjunto de todos os $n$ componentes.

Para um sistema em paralelo, o sistema falha se e somente se todos os componentes falham. A independência fornece a probabilidade de falha $\prod_i(1-p_i)$, de modo que a confiabilidade é um menos esse produto. Os conjuntos de caminho mínimos são conjuntos unitários, pois o funcionamento de qualquer um dos componentes basta, e o conjunto de corte mínimo é o conjunto de todos os componentes.

Para a configuração série-paralelo, o ramo 1 funciona com probabilidade $p_1 p_2$ pela multiplicação em série. Os dois ramos operam em paralelo, então a falha exige que o ramo 1 falhe e o ramo 2 falhe; a independência de todos os componentes fornece a probabilidade de falha $(1-p_1p_2)(1-p_3)$ e a confiabilidade é um menos a probabilidade de falha. Os conjuntos de caminho mínimos são $\{1,2\}$ e $\{3\}$; os conjuntos de corte mínimos são $\{3\}$ combinado com qualquer um de $\{1\}$ ou $\{2\}$, resultando em $\{1,3\}$ e $\{2,3\}$. Calcular a confiabilidade pela inclusão-exclusão dos cortes mínimos produz o mesmo resultado.

## Algoritmo e exemplo resolvido

Identifique a lógica do sistema como uma função booleana monótona, reduza-a a conjuntos de caminho mínimos ou a conjuntos de corte mínimos e, em seguida, calcule a probabilidade sob independência usando produtos para série e um menos produtos para paralelo. Para uma pequena árvore de blocos em série e em paralelo, simplifique de baixo para cima, bloco a bloco; a confiabilidade de cada bloco torna-se a probabilidade efetiva do componente em seu nível superior. Verifique os casos de contorno: um bloco sem caminho falha, e um bloco em paralelo com qualquer componente perfeitamente confiável é perfeitamente confiável.

Exemplo resolvido. Um sistema em série tem três componentes independentes com confiabilidades de 90, 80 e 70 por cento. Sua confiabilidade de sistema é
$$R = 0{,}90 \times 0{,}80 \times 0{,}70 = 0{,}504 = 50{,}40 \text{ por cento}.$$

Um sistema em paralelo tem três componentes independentes com confiabilidades de 50, 40 e 30 por cento. Sua probabilidade de falha é $0{,}50 \times 0{,}60 \times 0{,}70 = 0{,}21$, de modo que a confiabilidade do sistema é
$$R = 1 - 0{,}21 = 0{,}79 = 79{,}00 \text{ por cento}.$$

Para um sistema série-paralelo de dois ramos, sejam $p_1 = 80$ por cento e $p_2 = 90$ por cento os componentes em série no ramo 1 e seja $p_3 = 60$ por cento o único componente no ramo 2. A confiabilidade do ramo 1 é $0{,}80 \times 0{,}90 = 0{,}72$. Então
$$R = 1 - (1 - 0{,}72)(1 - 0{,}60) = 1 - 0{,}28 \times 0{,}40 = 1 - 0{,}112 = 0{,}888 = 88{,}80 \text{ por cento}.$$

## Contraexemplo

A independência é essencial para multiplicar as confiabilidades dos componentes em série. Suponha que dois componentes tenham cada um confiabilidade 0,90, mas falhem juntos devido a uma fonte de alimentação compartilhada, de modo que seus estados sejam perfeitamente correlacionados. Então o sistema em série funciona apenas quando ambos funcionam, o que ocorre com probabilidade 0,90, e não $0{,}90^2 = 0{,}81$. A dependência positiva aumenta a confiabilidade em série em relação ao produto de independência, ao mesmo tempo que reduz a confiabilidade em paralelo, porque a falha por causa comum anula a redundância.

Um segundo contraexemplo é uma função de estrutura não monótona, como um sistema que funciona apenas se exatamente um de dois componentes funcionar (uma configuração ou-exclusivo). Ele falha se ambos funcionarem, então melhorar um componente de funcional para falho pode transformar um sistema funcional em um sistema falho; a coerência falha e a álgebra de confiabilidade série-paralelo não se aplica.

## Erros comuns

Os estudantes frequentemente multiplicam as probabilidades de falha de um sistema em paralelo em vez de multiplicá-las para a falha e depois subtrair de um. Para dois componentes com confiabilidades 0,9 e 0,9, a confiabilidade em paralelo é $1 - 0{,}1 \times 0{,}1 = 0{,}99$, e não $0{,}1 \times 0{,}1 = 0{,}01$ nem $0{,}9 \times 0{,}9 = 0{,}81$.

Outro erro aplica fórmulas de independência a componentes com ambiente compartilhado ou falhas por causa comum. Um terceiro confunde um conjunto de caminho mínimo com um conjunto de corte mínimo; os conjuntos de caminho são suficientes para o sucesso, enquanto os conjuntos de corte são suficientes para a falha. Ao combinar confiabilidades de ramos, os estudantes às vezes calculam a média das confiabilidades dos ramos em paralelo em vez de calcular $1 - \prod(1-R_i)$.

## Conceitos relacionados

A teoria dos sistemas coerentes sustenta a confiabilidade em série e em paralelo e os sistemas $k$-de-$n$. A importância de Birnbaum diferencia a confiabilidade do sistema em relação à confiabilidade do componente, e as árvores de falhas combinam portas OR e AND correspondentes à lógica de falha em paralelo e em série.
