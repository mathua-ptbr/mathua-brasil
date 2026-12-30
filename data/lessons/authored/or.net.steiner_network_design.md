# Projeto de redes com custo fixo e desigualdades de corte

O projeto de redes com custo fixo paga um custo binário de abertura para cada arco que transporta fluxo positivo, além de um custo por unidade de fluxo. Isso modela decisões de infraestrutura, como construir enlaces, instalar cabos ou ampliar capacidade, nas quais o custo é dominado por uma taxa de instalação e não pelo uso. As desigualdades de corte expressam a exigência de que capacidade suficiente atravesse toda partição que separa a demanda da oferta, e elas formam a base dos algoritmos de planos de corte para projeto de redes.

## Definição e notação

Seja $G = (V, A)$ uma rede direcionada com variáveis binárias de projeto $y_a \in \{0,1\}$ para arcos $a \in A$, custo fixo de abertura $f_a \ge 0$, capacidade $U_a \ge 0$ e custo variável de fluxo $c_a \ge 0$. As variáveis de fluxo $f_a$ (ou $x_a$) satisfazem $0 \le x_a \le U_a y_a$, de modo que o fluxo no arco $a$ só é permitido se o arco estiver aberto. Um modelo de projeto de redes com custo fixo de mercadoria única minimiza
$$\sum_{a \in A} f_a y_a + \sum_{a \in A} c_a x_a$$
sujeito à conservação de fluxo com oferta na fonte $D$ e demanda no sumidouro $D$, às restrições de acoplamento $x_a \le U_a y_a$ e à integralidade $y_a \in \{0,1\}$. No problema da árvore de Steiner não direcionada, os terminais devem ser conectados por um subgrafo de custo de aresta mínimo, e todo corte que separa terminais deve conter ao menos uma aresta selecionada.

Para um corte $(S, V \setminus S)$, seja $\delta(S)$ o conjunto de arcos com uma extremidade em $S$ e outra fora. Em um grafo completo não direcionado com $|S| = a$ e $|V \setminus S| = b$, o número de arestas que cruzam o corte é $ab$.

## Hipóteses e dedução

O modelo de custo fixo supõe que custos e capacidades são constantes conhecidas, que abrir um arco incorre em seu custo fixo integral, seja o fluxo minúsculo ou grande, e que o fluxo no arco é contínuo. A relaxação linear substitui $y_a \in \{0,1\}$ por $0 \le y_a \le 1$ e, com frequência, assume $y_a = x_a/U_a$ no ótimo, o que subestima o preço da capacidade fracionária.

Uma desigualdade de corte para uma mercadoria única com demanda $D$ decorre da soma da conservação de fluxo sobre todos os nós de $S$ quando $S$ contém a fonte e não o sumidouro. Os arcos internos se cancelam, pois cada um contribui uma vez positivamente e uma vez negativamente, restando
$$\sum_{a \in \delta^+(S)} x_a - \sum_{a \in \delta^-(S)} x_a = D.$$
Como o fluxo reverso é não negativo, $\sum_{a \in \delta^+(S)} x_a \ge D$. Combinado com $x_a \le U_a y_a$, isso produz a desigualdade de corte de capacidade $\sum_{a \in \delta^+(S)} U_a y_a \ge D$. Todo projeto inteiro viável deve satisfazê-la para todo corte $s$-$t$.

Quando a capacidade deve ser atendida abrindo arcos paralelos idênticos de capacidade $u$, a demanda $d$ exige ao menos $\lceil d/u \rceil$ arcos abertos. Esse teto é, ele próprio, uma desigualdade de corte somada sobre o conjunto de arcos paralelos. Em geral, as desigualdades de corte são condições necessárias, e a relaxação linear reforçada por elas fornece limitantes inferiores usados dentro de branch-and-cut.

## Algoritmo e exemplo resolvido

Um esquema básico de branch-and-cut resolve a relaxação linear com as restrições de acoplamento, separa as desigualdades de corte violadas encontrando cortes mínimos com capacidades $U_a y_a$, adiciona os cortes violados e ramifica sobre as variáveis $y_a$ fracionárias. Para o transbordo puro com custo fixo em uma rede pequena, o mesmo método é conhecido como o problema de fluxo em redes com custo fixo. A variante da árvore de Steiner pode ser resolvida por programação dinâmica sobre subconjuntos de terminais, para poucos terminais, ou por programação inteira com restrições de corte.

Exemplo resolvido. Um projeto abre dois arcos com custos fixos $f_1 = 150$ e $f_2 = 80$. Ele envia $d = 12$ unidades de fluxo pelo primeiro arco a um custo unitário $c_1 = 3$ e nenhum fluxo pelo segundo. O custo total é
$$150 + 80 + 12 \times 3 = 230 + 36 = 266.$$

Em um corte de grafo completo que separa $a = 4$ nós de $b = 6$ nós, o número de arestas que cruzam o corte é $4 \times 6 = 24$. Toda árvore de Steiner que conecta terminais dos dois lados deve incluir ao menos uma dessas 24 arestas.

Para ampliação de capacidade, suponha que a demanda seja $d = 50$, que cada arco candidato paralelo tenha capacidade $u = 20$ e custo fixo de abertura $f = 100$. O número mínimo de arcos pela capacidade do corte é $\lceil 50/20 \rceil = 3$, logo o custo mínimo de abertura é $3 \times 100 = 300$.

## Contraexemplo

A relaxação linear das restrições de acoplamento pode ser estritamente fracionária e muito inferior ao ótimo inteiro. Suponha que a demanda seja 10, que um único arco tenha capacidade 10, custo fixo 100 e custo unitário de fluxo zero. Definir $y = 0,5$ e $x = 5$ é viável na relaxação e custa 50, mas nenhum projeto inteiro pode transportar 10 unidades a menos que $y = 1$, o que custa 100. A relaxação subestima o custo fixo porque escala a decisão de abertura linearmente com o fluxo.

Outra falha é verificar a capacidade de corte apenas para o corte de cardinalidade mínima. Cortes diferentes têm capacidades abertas diferentes. Um projeto pode satisfazer o corte com menos arestas e ainda violar um corte cujos arcos abertos estão saturados. Todo corte que separa deve ser verificado ou separado algoritmicamente.

## Erros comuns

Os estudantes frequentemente escrevem $x_a \le U_a$ sem o multiplicador $y_a$, permitindo fluxo em arcos não abertos. Outro erro é tratar o custo fixo como um encargo por unidade, o que elimina a decisão binária e fornece um limitante inferior inválido que pode subestimar o custo total.

Nas desigualdades de corte, esquecer a direção de $\delta^+(S)$ e $\delta^-(S)$ pode produzir um limitante com o sinal errado. Os estudantes também supõem que satisfazer os três cortes óbvios de um grafo pequeno garante a conectividade; as condições de corte devem valer para todos os subconjuntos, ou a formulação fica incompleta.

## Conceitos relacionados

O projeto de redes com custo fixo estende o fluxo de custo mínimo e o fluxo multicommodity ao adicionar decisões binárias de arco. Ele usa desigualdades de corte e planos de corte de modo muito semelhante ao uso de cortes de subciclo pelo TSP, e suas variantes capacitadas se conectam à localização de instalações quando os arcos representam enlaces abertos com limites de vazão.
