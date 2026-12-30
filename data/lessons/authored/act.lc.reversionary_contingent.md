# Anuidades reversíveis e seguros contingentes

Seguros contingentes e anuidades reversíveis fazem com que os benefícios dependam da ordem de morte entre duas vidas. Uma anuidade reversível paga a uma vida somente após outra vida ter morrido, enquanto um seguro contingente paga um benefício na morte de uma vida apenas se outra vida ainda estiver viva. Esses contratos têm expressões simples em termos de valores de vida única e de vidas conjuntas sob independência, e suas probabilidades de evento esclarecem o papel do desconto.

## Valor presente da anuidade reversível antecipada

Uma anuidade reversível antecipada de uma unidade por ano é pagável a uma vida com idade $y$ somente após a morte de outra vida independente com idade $x$. Seu valor presente pode ser expresso como a anuidade antecipada de vida única para $y$ menos a anuidade antecipada de vidas conjuntas para as duas vidas: $\ddot a_{y|\bar x}=\ddot a_y-\ddot a_{xy}$. Intuitivamente, pagar uma anuidade a $y$ enquanto ambos estão vivos mais pagá-la após $x$ morrer pagaria $y$ por toda a vida, de modo que subtrair a anuidade de vidas conjuntas deixa apenas o período após a morte de $x$. Sob sobrevivência anual constante $p_x,p_y$ e juros $i$, isso é $1/(1-p_yv)-1/(1-p_xp_yv)$. Com $p_x=0.9$, $p_y=0.8$, $i=0.05$, $\ddot a_y=4.2$, $\ddot a_{xy}=3.181818$ e $\ddot a_{y|\bar x}=1.018182$.

## Seguro contingente enquanto y sobrevive

Um seguro contingente paga uma unidade ao final do ano em que a vida $x$ morre, desde que a vida $y$ esteja viva nesse momento. Para vidas independentes com probabilidades de morte por ano, condicione em $x$ morrer no ano $k+1$ enquanto $y$ sobrevive até o final desse ano: $\Pr(K_x=k,K_y\ge k+1)={}_k p_x q_{x+k}\,{}_{k+1}p_y$. Se ambas as probabilidades de sobrevivência anuais forem constantes, $p_x$ e $p_y$, isso é $p_x^k q_x p_y^{k+1}$. Descontando e somando, obtém-se $q_x p_y v/(1-p_xp_yv)$. Com $p_x=0.9$, $p_y=0.8$, $i=0.05$, $q_x=0.1$, $v=20/21$, o numerador é $0.1(0.8)(20/21)=0.076190$ e o denominador é $1-0.72(20/21)=0.314286$, resultando em 0.242424.

## Probabilidade do evento contingente antes do desconto

Remover o fator de desconto fornece a probabilidade do evento contingente subjacente. A probabilidade de que $x$ morra durante um ano de apólice e $y$ sobreviva até o final desse ano é $\sum_{k\ge0}p_x^k q_x p_y^{k+1}=q_x p_y/(1-p_xp_y)$. Com $p_x=0.9$, $p_y=0.8$, isso é $0.08/(1-0.72)=0.285714$. Essa probabilidade é maior que o valor descontado do seguro contingente 0.242424 porque a morte pode ocorrer em anos futuros; a razão não é simplesmente $v$. A fórmula também destaca que o evento exige que $x$ morra primeiro com $y$ ainda vivo, de modo que empates são resolvidos pela convenção de que $y$ deve sobreviver até o final do ano da morte de $x$.

## Definição e notação

Para duas vidas independentes com idades $x$ e $y$, a anuidade reversível antecipada pagável a $y$ após a morte de $x$ é $\ddot a_{y|\bar x}=\ddot a_y-\ddot a_{xy}$, onde $\ddot a_y$ e $\ddot a_{xy}$ usam as mesmas hipóteses de juros e mortalidade. Um seguro contingente sobre a morte de $x$ enquanto $y$ sobrevive paga uma unidade ao final do ano, com valor presente atuarial $A_{x|y}^{\text{cont}}=\sum_{k=0}^\infty v^{k+1}p_x^k q_x p_y^{k+1}$ sob sobrevivência anual constante. A probabilidade de evento correspondente descarta o fator de desconto $v^{k+1}$. Todas as expressões assumem independência e $p_x,p_y<1$ para as somas geométricas.

## Hipóteses e escopo

- As duas vidas são independentes, de modo que o evento de uma morrer não altera a probabilidade de sobrevivência da outra.
- O momento do pagamento do benefício é discreto: anuidades antecipadas no início de cada ano e seguro ao final do ano da morte.
- A anuidade reversível começa somente após a morte de $x$; nenhum pagamento ocorre antes, mesmo que $y$ esteja vivo.
- As formas fechadas com sobrevivência constante exigem que as sobrevivências anuais $p_x,p_y$ sejam constantes ao longo dos anos e que os juros sejam constantes.

## Dedução

Seja $Y_y$ o valor presente de uma anuidade antecipada unitária para $y$ por toda a vida e $Y_{xy}$ o valor presente de uma anuidade antecipada unitária de vidas conjuntas que paga enquanto ambos estão vivos. Então $Y_y=Y_{xy}+Y_{y|\bar x}$ porque os pagamentos a $y$ após a morte de $x$ são disjuntos dos pagamentos conjuntos. Tomando as esperanças, obtém-se $\ddot a_{y|\bar x}=\ddot a_y-\ddot a_{xy}$. Para o seguro contingente, condicione no ano $k+1$ da morte de $x$ e exija que $y$ sobreviva até seu final: a probabilidade é $p_x^k q_x p_y^{k+1}$ sob sobrevivências constantes, de modo que somar $v^{k+1}$ vezes essa sequência geométrica em $p_xp_yv$ produz $q_xp_yv/(1-p_xp_yv)$. Descartando $v^{k+1}$ e somando, resta $q_xp_y/(1-p_xp_y)$.

## Exemplo resolvido

Use $p_x=0.9$, $p_y=0.8$ e $i=0.05$, de modo que $v=20/21=0.952381$. Então $\ddot a_y=1/(1-0.8v)=1/(1-16/21)=21/5=4.2$ e $\ddot a_{xy}=1/(1-0.72v)=1/(1-0.685714)=3.181818$. A anuidade reversível antecipada é $4.2-3.181818=1.018182$. Para o seguro contingente sobre a morte de $x$ enquanto $y$ está vivo, $q_xp_yv=(0.1)(0.8)(0.952381)=0.076190$ e $1-p_xp_yv=0.314286$, resultando em 0.242424. A probabilidade do evento contingente sem desconto é $q_xp_y/(1-p_xp_y)=0.08/0.28=0.285714$. A razão $0.242424/0.285714=0.848485$ é o fator de valor presente implícito na distribuição de tempo.

## Contraexemplo

Se as vidas não forem independentes, a subtração $\ddot a_{y|\bar x}=\ddot a_y-\ddot a_{xy}$ ainda vale porque é uma identidade sobre fluxos de caixa na mesma distribuição conjunta, mas calcular $\ddot a_{xy}$ a partir do produto das probabilidades de sobrevivência marginais falha. Por exemplo, se as vidas forem positivamente correlacionadas por meio de um risco compartilhado, a sobrevivência conjunta verdadeira é maior que o produto, de modo que $\ddot a_{xy}$ é maior e a anuidade reversível é menor do que a fórmula de independência sugere. Outra falha é interpretar a probabilidade do evento contingente como a probabilidade de que $x$ morra antes de $y$ em tempo contínuo; em tempo discreto, empates em que ambos morrem no mesmo ano são tratados de forma diferente, e a fórmula $q_xp_y/(1-p_xp_y)$ conta apenas os casos em que $y$ sobrevive até o final do ano da morte de $x$.

## Erro comum

Um erro comum é calcular a anuidade reversível como $\ddot a_x-\ddot a_{xy}$ em vez de $\ddot a_y-\ddot a_{xy}$. A primeira expressão paga após a morte de $y$ a $x$, o que é um contrato diferente; a probabilidade de sobrevivência do beneficiário deve corresponder ao símbolo da anuidade $y$. Outro erro é omitir o fator de sobrevivência extra $p_y$ no numerador do seguro contingente, escrevendo $q_xv/(1-p_xp_yv)$; isso paga na morte de $x$ independentemente de $y$ estar vivo, portanto não é contingente. Por fim, usar a probabilidade sem desconto como se fosse um valor presente atuarial ignora o momento do pagamento do benefício.

## Conceitos relacionados

Esta aula baseia-se em Status de vidas conjuntas e de último sobrevivente. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
