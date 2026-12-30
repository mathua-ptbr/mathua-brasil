# Localização de instalações sem capacidade e com capacidade

A localização de instalações decide onde abrir pontos de atendimento e como atribuir a demanda dos clientes a eles. Abrir um ponto incorre em um custo fixo independente do volume atendido, enquanto atender um cliente incorre em um custo de transporte por unidade. Modelos sem capacidade permitem que qualquer ponto aberto atenda demanda ilimitada, enquanto modelos com capacidade limitam a vazão de cada ponto. As cobranças fixas criam economias de escala e tornam a localização um problema de otimização combinatória.

## Definição e notação

Seja $I$ um conjunto de pontos candidatos para instalações e $J$ um conjunto de clientes. Cada ponto $i \in I$ tem custo fixo de abertura $f_i \ge 0$ e capacidade $U_i$ no modelo com capacidade. O cliente $j \in J$ tem demanda $d_j \ge 0$ e atribuir o cliente $j$ ao ponto $i$ custa $c_{ij}$ por unidade de demanda. Defina variáveis binárias $y_i \in \{0,1\}$ com $y_i = 1$ quando o ponto $i$ abre e variáveis de atribuição $x_{ij} \ge 0$ dando a fração do cliente $j$ atendida pelo ponto $i$. O modelo de localização de instalações sem capacidade é
$$\min \sum_{i \in I} f_i y_i + \sum_{i \in I} \sum_{j \in J} c_{ij} d_j x_{ij}$$
sujeito a $\sum_{i \in I} x_{ij} = 1$ para cada $j$, $x_{ij} \le y_i$ para todo $i,j$ e $y_i \in \{0,1\}$. A versão com capacidade acrescenta $\sum_{j \in J} d_j x_{ij} \le U_i y_i$ para cada ponto.

## Hipóteses e dedução

O modelo padrão assume custos de atribuição euclidianos ou conhecidos, demanda que pode ser dividida fracionariamente na relaxação linear, custos fixos e de transporte aditivos e nenhuma economia ou deseconomia além da cobrança fixa. No caso sem capacidade, se um ponto abre, cada cliente pode ser atribuído inteiramente ao seu ponto aberto mais barato porque não há acoplamento de capacidade. No caso com capacidade, a atribuição é limitada pela vazão do ponto e pode dividir a demanda.

A restrição de ligação $x_{ij} \le y_i$ impõe a implicação lógica de que o cliente $j$ só pode receber fluxo do ponto $i$ se o ponto $i$ abrir. Definir $y_i = 0$ força todos os $x_{ij} = 0$ para esse ponto. Se $y_i = 1$, a restrição de ligação fica inativa para $x_{ij} \le 1$.

Para a viabilidade com capacidade, a capacidade total aberta deve cobrir a demanda total. Se todas as instalações abertas são idênticas com capacidade $U$ e custo fixo $f$, o número mínimo exigido apenas pela capacidade é
$$k_{\min} = \left\lceil \frac{\sum_j d_j}{U} \right\rceil,$$
de modo que qualquer plano viável tem custo fixo de pelo menos $f k_{\min}$. Este é um limite inferior válido quando os pontos de instalação são idênticos, embora a geometria real de atribuição possa exigir mais pontos ou pontos diferentes.

O problema de localização de instalações sem capacidade é NP-difícil porque contém a cobertura de conjuntos como caso especial. Sua relaxação linear pode ser fortalecida por desigualdades válidas e resolvida por branch-and-bound ou algoritmos de aproximação, enquanto instâncias pequenas podem ser avaliadas enumerando subconjuntos de pontos abertos.

## Algoritmo e exemplo resolvido

Para instâncias pequenas, enumere os subconjuntos candidatos de pontos abertos, atribua cada cliente à sua instalação aberta mais barata e some os custos fixos e de transporte. Para instâncias maiores, use um solver de programação inteira com a formulação acima ou os algoritmos primal-dual e guloso de aproximação 3 para UFL métrico. Instâncias com capacidade usam o mesmo modelo de ramificação com linhas de capacidade adicionais e podem ser fortalecidas com desigualdades de cobertura de fluxo e de mochila.

Exemplo resolvido. Uma solução sem capacidade abre $k = 3$ instalações com custo fixo $f = 120$ cada. A demanda total é $d = 45$ unidades e o custo de transporte unitário é $c = 4$. O custo fixo é
$$3 \times 120 = 360,$$
o custo de transporte é
$$45 \times 4 = 180,$$
e o custo total é $360 + 180 = 540$.

Para uma instância com capacidade com demanda $d = 58$, capacidade idêntica $U = 15$ e custo fixo $f = 90$, o número mínimo de instalações pela capacidade é
$$\left\lceil \frac{58}{15} \right\rceil = 4,$$
com custo fixo mínimo $4 \times 90 = 360$.

Para dois pontos candidatos com demanda $d = 40$, o ponto A tem custo fixo 100 e custo de transporte unitário 2, enquanto o ponto B tem custo fixo 50 e custo de transporte unitário 5. O ponto A custa $100 + 2(40) = 180$ e o ponto B custa $50 + 5(40) = 250$, então a melhor escolha é o ponto A com custo total 180.

## Contraexemplo

Ignorar a capacidade pode escolher um conjunto aberto inviável. Suponha que dois clientes demandem 10 unidades cada. O ponto A tem o menor custo de transporte unitário e capacidade 10, enquanto o ponto B é mais caro com capacidade 20. Atribuir ambos os clientes a A minimiza o objetivo sem capacidade, mas viola a capacidade de A porque $10 + 10 = 20 > 10$. Uma solução viável deve encaminhar ao menos parte da demanda para B.

Um segundo contraexemplo é abrir um ponto sem demanda atribuída. O custo fixo $f_i > 0$ é puro desperdício, então uma solução ótima nunca abre uma instalação não utilizada. Em um plano proposto com um ponto aberto atendendo zero clientes, fechá-lo reduz estritamente o custo sem afetar a viabilidade.

## Erros comuns

Os estudantes às vezes cobram o custo fixo por unidade enviada em vez de uma vez por instalação aberta, o que elimina a economia de escala que define a localização de instalações. Outro erro omite a restrição de ligação $x_{ij} \le y_i$, permitindo que clientes recebam serviço de pontos fechados.

Em problemas com capacidade, usar a demanda total dividida pela capacidade sem arredondar para cima subestima o número de instalações idênticas. Um erro relacionado trata o limite inferior de capacidade como suficiente para a viabilidade quando as localizações dos pontos e os custos de atribuição podem exigir capacidade aberta adicional. Por fim, soluções fracionárias da relaxação linear com $y_i$ entre zero e um são relaxações, não decisões de abertura implementáveis.

## Conceitos relacionados

A localização de instalações baseia-se em modelos de transporte e designação e na ramificação de programação inteira. Ela se conecta ao roteamento de veículos porque a localização de depósitos e as rotas de entrega interagem, e ao projeto de redes com custo fixo porque abrir arcos compartilha a mesma lógica de ligação de custo fixo que abrir instalações.
