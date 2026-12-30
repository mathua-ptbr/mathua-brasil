# Pré-feixes em espaços topológicos

Um pré-feixe é um funtor contravariante dos abertos de um espaço topológico para conjuntos, grupos abelianos ou anéis. Ele associa dados locais a cada aberto e aplicações de restrição que transformam dados em um aberto maior em dados em um aberto menor. Todo feixe é um pré-feixe que satisfaz um axioma de colagem, mas um pré-feixe pode falhar em colar de forma precisa, de modo que exemplos de pré-feixes que não são feixes esclarecem exatamente o que a condição de feixe acrescenta.

## Definições e hipóteses

Seja $X$ um espaço topológico e seja $\mathcal{C}$ uma categoria como conjuntos, grupos abelianos ou anéis. Com a categoria dos abertos $\operatorname{Open}(X)$ em que os morfismos são inclusões, um pré-feixe $\mathcal{F}$ sobre $X$ com valores em $\mathcal{C}$ é um funtor contravariante
$$\mathcal{F}:\operatorname{Open}(X)^{\mathrm{op}}\to\mathcal{C}.$$
Assim, para cada aberto $U\subset X$ tem-se um objeto $\mathcal{F}(U)$ de seções, e para $V\subset U$ uma aplicação de restrição
$$\operatorname{res}_{U,V}:\mathcal{F}(U)\to\mathcal{F}(V)$$
satisfazendo $\operatorname{res}_{U,U}=\operatorname{id}$ e $\operatorname{res}_{U,W}=\operatorname{res}_{V,W}\circ\operatorname{res}_{U,V}$ sempre que $W\subset V\subset U$.

**Definição.** Um morfismo de pré-feixes $\varphi:\mathcal{F}\to\mathcal{G}$ é uma transformação natural: uma família de aplicações $\varphi_U:\mathcal{F}(U)\to\mathcal{G}(U)$ que comuta com todas as aplicações de restrição. Se $\mathcal{F}$ é um pré-feixe de anéis, então cada $\mathcal{F}(U)$ é um anel e cada aplicação de restrição é um homomorfismo de anéis. O pré-feixe é chamado separado se duas seções que coincidem em uma cobertura são iguais, e um feixe se, além disso, seções compatíveis colam de forma única.

## Teorema e demonstração

**Teorema.** Seja $X$ um espaço topológico e seja $\{U_i\}_{i\in I}$ uma cobertura aberta de um aberto $U\subset X$. Um pré-feixe $\mathcal{F}$ de conjuntos é um feixe se, e somente se, para toda cobertura desse tipo a aplicação
$$\mathcal{F}(U)\longrightarrow \prod_{i\in I}\mathcal{F}(U_i)\underset{\prod_{i,j}\mathcal{F}(U_i\cap U_j)}{\rightrightarrows}$$
que envia $s\mapsto(s|_{U_i})$ é um equalizador: duas famílias $(s_i)$ coincidem em todas as interseções $U_i\cap U_j$ precisamente quando provêm de um único $s\in\mathcal{F}(U)$.

**Esboço da demonstração.** A condição de equalizador é exatamente o par de axiomas de feixe. A injetividade da aplicação exibida é a localidade: se $s,t\in\mathcal{F}(U)$ têm a mesma restrição a todo $U_i$, então $s=t$. A condição sobre a imagem é a colagem: uma família compatível $(s_i)$ tem no máximo uma seção global, e a existência de uma seção global é exatamente a exigência de que toda família compatível provenha de algum $s\in\mathcal{F}(U)$. A compatibilidade nas interseções dois a dois é suficiente porque a igualdade de restrições é uma afirmação local em cada ponto uma vez que a cobertura cola; em uma categoria sem produtos, formula-se a mesma condição por meio de produtos fibrados. Essa derivação explica por que os feixes são pré-feixes cujas seções em uma união são determinadas local e completamente.

Todo feixe é um pré-feixe ao se esquecer o axioma de colagem. A recíproca falha para pré-feixes constantes em espaços desconexos e para funções limitadas sob a restrição usual.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Seja $X=\{p,q\}$ um espaço discreto de dois pontos com abertos $\emptyset,\{p\},\{q\},\{p,q\}$. Defina um pré-feixe de anéis $\mathcal{F}$ por
$$\mathcal{F}(\emptyset)=0,\qquad \mathcal{F}(\{p\})=\mathcal{F}(\{q\})=k,\qquad \mathcal{F}(X)=k\times k,$$
com aplicações de restrição dadas pelas projeções nas duas coordenadas e aplicações nulas para o vazio. As identidades funtoriais decorrem imediatamente da associatividade das projeções. Para a cobertura $X=\{p\}\cup\{q\}$, a condição de feixe vale porque um par compatível é simplesmente um par arbitrário em $k\times k$, coincidindo com $\mathcal{F}(X)$. Assim, $\mathcal{F}$ é de fato um feixe sobre o espaço discreto.

**Contraexemplo.** O pré-feixe constante com $\mathcal{F}(U)=k$ para todo aberto não vazio $U$ e todas as aplicações de restrição iguais à identidade é um pré-feixe, mas não é um feixe sobre o espaço discreto de dois pontos. As seções $1\in\mathcal{F}(\{p\})$ e $0\in\mathcal{F}(\{q\})$ são compatíveis porque suas restrições a $\{p\}\cap\{q\}=\emptyset$ são iguais. No entanto, $\mathcal{F}(X)=k$ não tem elemento que se restrinja simultaneamente a 1 em $p$ e a 0 em $q$, de modo que a colagem falha.

**Erro comum.** Os estudantes frequentemente dizem que um pré-feixe é apenas um feixe sem mencionar a colagem, ou que qualquer família de seções locais cola. O exemplo do pré-feixe constante mostra que a compatibilidade nas interseções é necessária e que o valor em uma união deve ser grande o suficiente para conter todos os pares de seções locais. Em geral, a feixificação é necessária antes que a colagem funcione globalmente.

## Conceitos relacionados

Esta aula se apoia em funtores contravariantes e abertos. Ela conduz a feixes, talos, feixificação, espaços anelados e esquemas construídos a partir de feixes de anéis.
