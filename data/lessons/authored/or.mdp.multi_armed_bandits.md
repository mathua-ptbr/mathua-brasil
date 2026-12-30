# Bandits de múltiplos braços e limites inferiores de arrependimento

Problemas de bandit de múltiplos braços modelam experimentos sequenciais com várias distribuições de recompensa desconhecidas, em que cada acionamento produz uma recompensa e atualiza o conhecimento apenas sobre o braço escolhido. O objetivo é maximizar a recompensa acumulada ou minimizar o arrependimento em relação a acionar o melhor braço desde o início. A exploração é necessária para identificar bons braços, enquanto a explotação rende recompensa, e o compromisso é quantificado por limites inferiores assintóticos de arrependimento envolvendo a divergência de Kullback-Leibler.

## Definição e notação

Há $K$ braços com distribuições de recompensa tendo médias $\mu_1,\dots,\mu_K$. A cada instante $t = 1,\dots,T$ o aprendiz seleciona um braço $I_t$, observa a recompensa $X_t$ sorteada independentemente da distribuição desse braço e acumula $\sum_{t=1}^T X_t$. Seja $\mu^* = \max_k \mu_k$ a melhor média. O arrependimento acumulado é
$$R_T = T \mu^* - \mathbb{E}\left[\sum_{t=1}^T X_t\right] = \sum_{k=1}^{K} \Delta_k \mathbb{E}[N_k(T)],$$
em que $\Delta_k = \mu^* - \mu_k$ é a lacuna de subotimalidade e $N_k(T)$ é o número de acionamentos do braço $k$. O arrependimento simples no horizonte $T$ é a lacuna $\Delta_{\hat{k}_T}$ do braço recomendado, uma grandeza diferente.

Para braços de Bernoulli com probabilidades de sucesso $p$ e $q$, a divergência de Kullback-Leibler é
$$D_{\mathrm{KL}}(p \| q) = p \ln\frac{p}{q} + (1-p)\ln\frac{1-p}{1-q}.$$
Para dois braços de Bernoulli com médias $p$ e $q$, o limite inferior assintótico de Lai-Robbins afirma que qualquer política uniformemente boa satisfaz
$$\liminf_{T \to \infty} \frac{\mathbb{E}[N_k(T)]}{\ln T} \ge \frac{1}{D_{\mathrm{KL}}(p_k \| p^*)}$$
para cada braço subótimo $k$, implicando um limite inferior de arrependimento da ordem de $\sum_k \Delta_k \ln T / D_{\mathrm{KL}}(p_k \| p^*)$.

## Hipóteses e dedução

O modelo padrão de bandit supõe que os braços são independentes, que as recompensas de um braço fixo são independentes ao longo do tempo e identicamente distribuídas, que o aprendiz observa apenas a recompensa do braço escolhido e que o horizonte ou o objetivo é conhecido. Os limites inferiores de Lai-Robbins supõem que as distribuições pertencem a uma família paramétrica regular, que a política é uniformemente boa em todos os valores dos parâmetros e que a lacuna é positiva. Para limites em tempo finito, hipóteses adicionais, como recompensas subgaussianas ou limitadas, são necessárias para obter constantes explícitas.

A decomposição do arrependimento decorre de observar que a média ótima $\mu^*$ é obtida em cada acionamento se o melhor braço for sempre jogado. Cada acionamento do braço $k$ perde $\Delta_k$ em esperança em relação a essa referência, de modo que a linearidade da esperança fornece $R_T = \sum_k \Delta_k \mathbb{E}[N_k(T)]$. Essa identidade converte a maximização de recompensa em minimização de acionamentos subótimos esperados.

O limite inferior de KL surge do teste de hipóteses entre duas instâncias de bandit que diferem apenas na distribuição do braço $k$. Para ter desempenho quase igualmente bom sob ambas as instâncias, a política precisa reunir informação suficiente para distingui-las. O número esperado de acionamentos do braço $k$ necessário para separar distribuições com divergência de KL $D_{\mathrm{KL}}(p_k \| p^*)$ cresce como $\ln T / D_{\mathrm{KL}}$ pela desigualdade de mudança de medida para razões de probabilidade sequenciais. Se o braço $k$ for acionado muito menos, as duas instâncias são estatisticamente indistinguíveis com erro não desprezível, forçando ou grande arrependimento sob uma instância ou falha da condição de uniformemente boa. Somando sobre os braços subótimos, obtém-se o limite inferior logarítmico de arrependimento.

Um algoritmo de limite superior de confiança, como o UCB1, equilibra a exploração adicionando um bônus $\sqrt{2\ln T/n_k}$ à média empírica de cada braço com $n_k$ acionamentos. O bônus diminui à medida que um braço é amostrado e cresce lentamente com o horizonte $T$, garantindo que cada braço subótimo seja acionado apenas logaritmicamente poucas vezes e igualando a ordem do limite inferior a menos de constantes.

## Algoritmo e exemplo resolvido

Para o aprendizado no estilo UCB, inicialize cada braço com um acionamento, calcule a média empírica $\hat\mu_k$ e a contagem de acionamentos $n_k$, selecione o braço que maximiza $\hat\mu_k + \sqrt{2\ln t / n_k}$ no instante $t$, observe a recompensa, atualize a média e a contagem e repita. Para analisar o arrependimento, calcule as lacunas $\Delta_k$, as contagens de acionamentos e a decomposição do arrependimento; para informação de Bernoulli, calcule as divergências de KL em nats.

Exemplo resolvido. Um bandit de dois braços compara braços de Bernoulli com probabilidades de sucesso $p = 0,70$ e $q = 0,30$. A divergência de KL é
$$D_{\mathrm{KL}}(0,7 \| 0,3) = 0,7 \ln\frac{0,7}{0,3} + 0,3 \ln\frac{0,3}{0,7}.$$
Como $\ln(0,3/0,7) = -\ln(0,7/0,3)$, isso simplifica para $(0,7 - 0,3)\ln(7/3) = 0,4 \times 0,8473 \approx 0,3389$ nats.

Para o arrependimento acumulado, suponha que o horizonte seja $T = 500$, que o braço 1 seja acionado 120 vezes com lacuna $\Delta_1 = 3$ unidades de recompensa e que os 380 acionamentos restantes sejam no braço 2 com lacuna $\Delta_2 = 1$. Então
$$R_T = 120 \times 3 + 380 \times 1 = 360 + 380 = 740.$$

Para o bônus de exploração do UCB com horizonte $T = 400$ e um braço acionado $n = 16$ vezes,
$$\sqrt{\frac{2\ln 400}{16}} = \sqrt{\frac{2 \times 5,9915}{16}} = \sqrt{0,7489} \approx 0,8654.$$

## Contraexemplo

Um algoritmo puramente guloso que sempre aciona o braço com a maior média empírica pode se fixar em um braço subótimo para sempre. Suponha que o braço 1 seja ótimo com média 0,8 e o braço 2 tenha média 0,4, mas que no primeiro acionamento o braço 2 retorne 1 e o braço 1 retorne 0. O guloso vê médias empíricas 0 contra 1, continua acionando o braço 2 e pode nunca reunir amostras suficientes do braço 1 para corrigir sua estimativa. O arrependimento esperado então cresce linearmente em $T$ com probabilidade positiva, violando a taxa de otimalidade logarítmica.

Um segundo contraexemplo é aplicar o limite inferior de Lai-Robbins a braços determinísticos ou perfeitamente correlacionados, em que a divergência de KL entre as distribuições é zero ou infinita. Se dois braços são indistinguíveis ($p_k = p^*$), a lacuna é zero e o limite não é informativo. Se os braços são correlacionados ou as recompensas ocorrem em ambientes não estacionários, as hipóteses de distribuição fixa e independente falham e as políticas de índice podem não ser ótimas.

## Erros comuns

Os estudantes frequentemente minimizam o arrependimento simples ou maximizam a média empírica imediata ignorando a exploração. O objetivo do bandit é o arrependimento acumulado ao longo da sequência de acionamentos, que penaliza cada acionamento subótimo, e não apenas a recomendação final.

Um erro frequente troca os argumentos da divergência de KL. $D_{\mathrm{KL}}(p \| q)$ não é simétrica: $D_{\mathrm{KL}}(0,7 \| 0,3)$ difere de $D_{\mathrm{KL}}(0,3 \| 0,7)$ a menos que $p+q=1$, caso em que coincidem. Em geral, denominadores e probabilidades devem corresponder às distribuições verdadeira e alternativa. Outro erro comum usa o erro padrão sem o termo de exploração $\ln T$ no UCB ou trata o índice UCB como uma estimativa da média verdadeira em vez de um limite superior otimista.

## Conceitos relacionados

Bandits de múltiplos braços conectam probabilidade e teoria da informação por meio da decomposição do arrependimento e da divergência de KL. Eles levam a políticas de índice de Gittins e algoritmos de limite superior de confiança e compartilham a estrutura de programação dinâmica de exploração-explotacão dos MDPs e da otimização por simulação.
