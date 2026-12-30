# Complexidade da teia alimentar e o limite de estabilidade de May

Ecólogos outrora esperavam que teias alimentares mais complexas, com muitas espécies e ligações fortes, fossem mais estáveis. Robert May modelou grandes comunidades aleatórias com matrizes de interação aleatórias e encontrou a tendência oposta: a estabilidade torna-se menos provável à medida que a riqueza de espécies, a conectância ou a intensidade de interação aumentam. O limite de May fornece uma heurística simples de estabilidade local que compara a intensidade de interação multiplicada pela raiz quadrada do número de espécies vezes a conectância com um.

## Hipóteses do modelo

Considere uma comunidade de $S$ espécies linearizada no equilíbrio como $\dot{\mathbf{u}}=J\mathbf{u}$, em que $J$ é uma grande matriz aleatória $S\times S$. As entradas diagonais representam autorregulação e são tomadas negativas, por exemplo $-1$, enquanto as entradas fora da diagonal são nulas com probabilidade $1-C$ e sorteadas independentemente de uma distribuição com variância $\sigma^2$ com probabilidade $C$, em que $C\in(0,1)$ é a conectância. O modelo clássico de May fixa a autorregulação diagonal em $-1$, assume média zero e entradas independentes e pergunta pelo raio dos autovalores no plano complexo à medida que $S$ cresce.

## Modelo de matriz aleatória de May para teias alimentares

May modelou o jacobiano da comunidade como $J=-I+A$, em que $A$ é uma matriz aleatória com cada entrada fora da diagonal não nula com probabilidade $C$ e valores não nulos de magnitude típica $\sigma$. A intensidade média de interação é tomada como zero, de modo que um viés mutualista ou competitivo não domine. A estabilidade do equilíbrio exige que todo autovalor de $J$ tenha parte real negativa. Como $J=-I+A$, a estabilidade é equivalente a todo autovalor de $A$ estar dentro do disco unitário centrado na origem. Uma matriz aleatória simétrica com variância $\sigma^2$ tem autovalores espalhados com raio da ordem de $\sigma\sqrt{SC}$ pelo escalonamento do semicírculo de Wigner. Para matrizes não simétricas, a lei circular de Girko fornece um disco de autovalores de raio $\sigma\sqrt{SC}$ no limite de $S$ grande.

## Dedução

### Limite de estabilidade e intensidade crítica de interação

O critério de May compara $\sigma\sqrt{SC}$ com a intensidade de autorregulação, aqui igual a um. A comunidade é localmente estável com alta probabilidade no limite de $S$ grande quando $\sigma\sqrt{SC}<1$ e instável quando a desigualdade se inverte. Resolvendo para a intensidade crítica de interação, obtém-se $\sigma_c=\frac{1}{\sqrt{SC}}$. Para $S$ e $C$ fixos, o limite diz que interações médias mais fortes tornam a instabilidade mais provável. O resultado é assintótico e probabilístico: uma realização individual pode ser estável acima do limiar ou instável abaixo dele, mas a probabilidade concentra-se à medida que $S$ cresce. Um parâmetro de complexidade $\mathcal{C}=\sigma\sqrt{SC}$ é usado como diagnóstico adimensional.

## Compromisso entre riqueza de espécies e conectância

A condição de estabilidade também pode ser resolvida para o número máximo de espécies compatível com $\sigma$ e $C$ dados: $S_c=\frac{1}{\sigma^2 C}$. Dobrar a riqueza de espécies reduz à metade a variância de interação permitida com conectância fixa, de modo que teias aleatórias maiores exigem interações médias mais fracas para manter a estabilidade local. Aumentar a conectância tem o mesmo efeito desestabilizador que aumentar $S$, e é por isso que o resultado de May desafiou a intuição de que teias alimentares mais ricas e mais conectadas são automaticamente mais estáveis. O limite não proíbe teias estáveis complexas; ele diz que a complexidade deve ser compensada por ligações fracas, autorregulação ou padrões de interação estruturados, como modularidade e hierarquia trófica.

## Exemplo resolvido

Tome $S=100$, conectância $C=0.20$ e intensidade de interação $\sigma=0.30$. Então $SC=20$, $\sqrt{SC}=\sqrt{20}\approx 4.472$ e o parâmetro de complexidade de May é $\sigma\sqrt{SC}=0.30\cdot 4.472\approx 1.342>1$. A previsão da matriz aleatória é, portanto, instabilidade. A intensidade crítica de interação nesse $S$ e $C$ é $\sigma_c=1/\sqrt{20}\approx 0.224$. Para restaurar a estabilidade com $\sigma=0.30$ e $C=0.20$, seria necessário um máximo de riqueza $S_c=\frac{1}{0.3^2\cdot 0.2}=\frac{1}{0.018}\approx 55.56$ espécies, de modo que o limiar previsto fica entre 55 e 56 espécies.

## Contraexemplo e limitações

O limite de May é uma aproximação de matriz aleatória grande, não um teorema sobre toda teia alimentar. Comunidades reais frequentemente têm estrutura não aleatória: autorregulação forte, ligações de alimentação fracas, compartimentos modulares e interações tróficas assimétricas que podem estabilizar teias acima do limite aleatório. O modelo também toma as intensidades de interação no equilíbrio como constantes e ignora extinção não linear, dispersão e ruído ambiental. Aplicar $\sigma_c=1/\sqrt{SC}$ a uma teia pequena com $S=2$ ou a uma matriz estruturada pode dar resultados enganosos, porque as hipóteses assintóticas de matriz aleatória falham. Por fim, a conectância $C$ como probabilidade deve estar entre zero e um; substituir porcentagens como 20 em vez de 0.20 desloca o limiar em ordens de magnitude.

### Erro comum

Os estudantes frequentemente invertem a desigualdade, afirmando que um $\sigma\sqrt{SC}$ maior significa mais estabilidade porque mais interações unem a comunidade. No resultado de May, um parâmetro de complexidade maior significa instabilidade mais provável. Outro erro é tratar $S_c$ como uma contagem inteira com certeza; ele é um limiar contínuo proveniente de um limite assintótico. Por fim, podem usar a conectância como porcentagem em $\sigma\sqrt{SC}$ sem converter 20 por cento em 0.20.

## Conceitos relacionados

Esta aula baseia-se na estabilidade do jacobiano da comunidade e em álgebra linear. Ela se conecta à estrutura da teia alimentar, à biodiversidade e ao debate estabilidade-complexidade em ecologia.
