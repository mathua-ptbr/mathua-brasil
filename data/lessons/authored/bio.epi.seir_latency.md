# Latência no SEIR e dinâmica do intervalo serial

Muitas infecções têm um período de exposição durante o qual o indivíduo está infectado, mas ainda não é infeccioso. O modelo SEIR insere uma classe de expostos entre suscetíveis e infecciosos. A latência alonga o intervalo de geração e altera o momento de uma epidemia mesmo quando $R_0$ permanece inalterado, de modo que o crescimento pode ser desacelerado sem reduzir a transmissibilidade total.

## Hipóteses do modelo

Sejam $S,E,I,R$ as contagens de suscetíveis, expostos, infecciosos e recuperados com população constante $N=S+E+I+R$. Os indivíduos expostos progridem para infecciosos à taxa $\sigma>0$, de modo que o período latente médio é $1/\sigma$. Os indivíduos infecciosos se recuperam à taxa $\gamma>0$, com período infeccioso médio $1/\gamma$. A transmissão é $\beta SI/N$, sem transmissão a partir de indivíduos expostos na versão mais simples. As equações são $\dot S=-\beta SI/N$, $\dot E=\beta SI/N-\sigma E$, $\dot I=\sigma E-\gamma I$, $\dot R=\gamma I$.

## Modelo SEIR e classe latente

As equações do SEIR são $\dot S=-\beta SI/N$, $\dot E=\beta SI/N-\sigma E$, $\dot I=\sigma E-\gamma I$ e $\dot R=\gamma I$. A classe de expostos $E$ acumula novas infecções e perde indivíduos para a classe infecciosa à taxa per capita $\sigma$. O tempo de permanência em $E$ é exponencial com média $1/\sigma$ quando $\sigma$ é constante. Somando as quatro equações, obtém-se $\dot S+\dot E+\dot I+\dot R=0$, de modo que $N$ é conservado. Impor $\dot E=0$ e $\dot I=0$ em $E=I=0$ recupera o estado livre de doença; um surto em crescimento exige $R_0=\beta/\gamma>1$ como no SIR, pois cada caso infeccioso ainda tem período infeccioso médio $1/\gamma$.

## Intervalo serial e sobrevivência na latência

Com períodos latente e infeccioso exponenciais independentes, o tempo latente médio é $1/\sigma$ e o tempo infeccioso médio é $1/\gamma$. O intervalo serial médio, do início dos sintomas de um caso ao início dos sintomas do caso secundário, é aproximadamente a soma $1/\sigma+1/\gamma$ quando a transmissão pré-sintomática é ignorada ou os estágios são medidos a partir da infecção. Se o período latente é medido a partir da infecção, o tempo de geração é a soma dos períodos latente e infeccioso médios. A probabilidade de que um indivíduo recém-exposto ainda esteja latente no instante $t$ é $P(T_E>t)=e^{-\sigma t}$, devido à propriedade sem memória da distribuição exponencial. Assim, um $\sigma$ maior encurta a latência e faz a curva de sobrevivência decair mais rápido.

## Dedução

### Taxa de transmissão a partir de R0

No SEIR, como no SIR, $R_0=\beta/\gamma$ quando a transmissão provém apenas de indivíduos infecciosos e o período infeccioso é exponencial. Resolvendo para a taxa de transmissão, obtém-se $\beta=R_0\gamma$. Se $R_0=3$ e $\gamma=0.2$ por dia, então $\beta=0.6$ por dia, o que em unidades de porcentagem por dia é 60 por cento ao dia. A latência $\sigma$ não aparece em $R_0$ nesse modelo mais simples porque os indivíduos expostos não transmitem e todo sobrevivente do período latente entra na mesma classe infecciosa. A latência afeta, sim, a taxa de crescimento inicial: a linearização fornece a equação característica $(\lambda+\sigma)(\lambda+\gamma)=\beta\sigma$, que tem raiz positiva menor que o valor do SIR $\beta-\gamma$.

## Exemplo resolvido

Uma infecção SEIR tem $\sigma=0.25$ por dia e $\gamma=0.2$ por dia. O tempo latente médio é $1/0.25=4$ dias e o tempo infeccioso médio é $1/0.2=5$ dias, de modo que o intervalo de geração médio é cerca de $4+5=9$ dias. A probabilidade de uma pessoa exposta permanecer latente após 4 dias é $e^{-0.25\cdot 4}=e^{-1}\approx 0.3679$, ou 36,79 por cento. Se $R_0=3$, então $\beta=R_0\gamma=3\cdot 0.2=0.6$ por dia. Para comparação, um modelo sem latência e com as mesmas taxas teria taxa de crescimento inicial $0.6-0.2=0.4$ por dia, enquanto a latência no SEIR retarda a ascensão.

## Contraexemplo e limitações

A latência nem sempre deixa $R_0$ inalterado: se os indivíduos expostos podem transmitir, se o período latente não é exponencial ou se a infecciosidade varia ao longo do período infeccioso, o cálculo pela matriz de próxima geração muda. A soma simples $1/\sigma+1/\gamma$ é o intervalo de geração médio apenas quando os dois estágios são independentes e toda a transmissão ocorre durante o estágio infeccioso. Se os sintomas começam antes do fim da latência, o intervalo serial observado pode ser mais curto que o intervalo de geração e até negativo, devido à transmissão pré-sintomática. Por fim, períodos latentes exponenciais concentram massa considerável perto de latência zero, o que pode não corresponder a um vírus com período de incubação bem definido.

### Erro comum

Os estudantes frequentemente escrevem o intervalo serial médio como $1/(\sigma+\gamma)$ ou $\sigma+\gamma$ em vez de $1/\sigma+1/\gamma$. Outro erro é incluir a latência em $R_0$ como $\beta/(\gamma+\sigma)$; isso trata a latência como remoção e está errado quando os indivíduos expostos acabam se tornando infecciosos. Por fim, podem interpretar $\sigma$ como o período latente médio em vez de seu inverso.

## Conceitos relacionados

Esta aula se apoia no modelo SIR e em R0. Ela conduz à matriz de próxima geração, a modelos de doenças transmitidas por vetores e à previsão de epidemias com intervalos de geração.
