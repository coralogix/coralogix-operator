# API Reference

Packages:

- [coralogix.com/v1alpha1](#coralogixcomv1alpha1)
- [coralogix.com/v1beta1](#coralogixcomv1beta1)

# coralogix.com/v1alpha1

Resource Types:

- [Action](#action)

- [AICustomEvaluation](#aicustomevaluation)

- [AIEvaluation](#aievaluation)

- [AlertScheduler](#alertscheduler)

- [AlertSet](#alertset)

- [ApiKey](#apikey)

- [ArchiveLogsTarget](#archivelogstarget)

- [ArchiveMetricsTarget](#archivemetricstarget)

- [ArchiveRetentions](#archiveretentions)

- [ConfigurationGroup](#configurationgroup)

- [Connector](#connector)

- [CustomEnrichment](#customenrichment)

- [CustomRole](#customrole)

- [Dashboard](#dashboard)

- [DashboardsFolder](#dashboardsfolder)

- [Enrichment](#enrichment)

- [Events2Metric](#events2metric)

- [GlobalRouter](#globalrouter)

- [Group](#group)

- [Integration](#integration)

- [IPAccess](#ipaccess)

- [OutboundWebhook](#outboundwebhook)

- [Preset](#preset)

- [ProductAnalyticsSettings](#productanalyticssettings)

- [QuotaAllocationRuleSet](#quotaallocationruleset)

- [RecordingRuleGroupSet](#recordingrulegroupset)

- [RuleGroup](#rulegroup)

- [SavedFunnel](#savedfunnel)

- [SavedHeatmap](#savedheatmap)

- [SavedPathway](#savedpathway)

- [Scope](#scope)

- [SLO](#slo)

- [TCOLogsPolicies](#tcologspolicies)

- [TCORumPolicies](#tcorumpolicies)

- [TCOTracesPolicies](#tcotracespolicies)

- [Team](#team)

- [ViewFolder](#viewfolder)

- [View](#view)




## Action
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Action is the Schema for the actions API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Action</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#actionspec">spec</a></b></td>
        <td>object</td>
        <td>
          ActionSpec defines the desired state of a Action.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#actionstatus">status</a></b></td>
        <td>object</td>
        <td>
          ActionStatus defines the observed state of a Action.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Action.spec
<sup><sup>[↩ Parent](#action)</sup></sup>



ActionSpec defines the desired state of a Action.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>sourceType</b></td>
        <td>enum</td>
        <td>
          Source type.<br/>
          <br/>
            <i>Enum</i>: log, dataMap<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL. Must start with http:// or https://.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>applicationNames</b></td>
        <td>[]string</td>
        <td>
          The application names.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>dpxlFilter</b></td>
        <td>string</td>
        <td>
          The dpxl filter. The server stores a non-empty filter with the version prefix, for example `<v1> $d.severity == 'ERROR'`. An empty string stays empty.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>isHidden</b></td>
        <td>boolean</td>
        <td>
          A per-user UI preference that hides the action. Replace requires it and ignores a changed value, and Create does not take it. Defaults to false.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>isPrivate</b></td>
        <td>boolean</td>
        <td>
          Whether only the creating user sees the action. The operator uses an API key, and a private action needs a user, so the API accepts only false. The value cannot change after Create. Defaults to false.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: isPrivate is immutable</li>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>subsystemNames</b></td>
        <td>[]string</td>
        <td>
          The subsystem names.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#actionspecurlfieldsindex">urlFields</a></b></td>
        <td>[]object</td>
        <td>
          The url fields. Each field requires both name and required, and names must be unique within the list.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Action.spec.urlFields[index]
<sup><sup>[↩ Parent](#actionspec)</sup></sup>



ActionUrlField is the UrlField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>required</b></td>
        <td>boolean</td>
        <td>
          The required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Action.status
<sup><sup>[↩ Parent](#action)</sup></sup>



ActionStatus defines the observed state of a Action.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#actionstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Action.status.conditions[index]
<sup><sup>[↩ Parent](#actionstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## AICustomEvaluation
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






AICustomEvaluation is the Schema for the aicustomevaluations API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>AICustomEvaluation</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#aicustomevaluationspec">spec</a></b></td>
        <td>object</td>
        <td>
          AICustomEvaluationSpec defines the desired state of a AICustomEvaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aicustomevaluationstatus">status</a></b></td>
        <td>object</td>
        <td>
          AICustomEvaluationStatus defines the observed state of a AICustomEvaluation.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AICustomEvaluation.spec
<sup><sup>[↩ Parent](#aicustomevaluation)</sup></sup>



AICustomEvaluationSpec defines the desired state of a AICustomEvaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>instructions</b></td>
        <td>string</td>
        <td>
          Instructions sent to the LLM evaluator. Must contain at least one of {prompt}, {response}, or {chat_history}.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name of the custom evaluation.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>policyType</b></td>
        <td>enum</td>
        <td>
          Policy type identifier.<br/>
          <br/>
            <i>Enum</i>: quality, security<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#aicustomevaluationspecapplicationsindex">applications</a></b></td>
        <td>[]object</td>
        <td>
          AI applications to link this custom evaluation to, selected by application and subsystem. Defaults to no linked applications.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aicustomevaluationspeccriteria">criteria</a></b></td>
        <td>object</td>
        <td>
          Acceptable and prohibited criteria for this custom evaluation. Defaults to empty criteria.<br/>
          <br/>
            <i>Validations</i>:<li>(!has(self.acceptable) || !has(self.acceptable.examples) || !has(self.prohibited) || !has(self.prohibited.examples)) || size(self.acceptable.examples) + size(self.prohibited.examples) <= 100: criteria can include at most 100 total examples across acceptable and prohibited criteria</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>shouldIncludeSystemPrompt</b></td>
        <td>boolean</td>
        <td>
          Whether to include the system prompt in the LLM input. Defaults to false.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AICustomEvaluation.spec.applications[index]
<sup><sup>[↩ Parent](#aicustomevaluationspec)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>application</b></td>
        <td>string</td>
        <td>
          AI application name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>subsystem</b></td>
        <td>string</td>
        <td>
          AI application subsystem.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AICustomEvaluation.spec.criteria
<sup><sup>[↩ Parent](#aicustomevaluationspec)</sup></sup>



Acceptable and prohibited criteria for this custom evaluation. Defaults to empty criteria.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#aicustomevaluationspeccriteriaacceptable">acceptable</a></b></td>
        <td>object</td>
        <td>
          Criteria and examples for acceptable responses.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aicustomevaluationspeccriteriaprohibited">prohibited</a></b></td>
        <td>object</td>
        <td>
          Criteria and examples for prohibited responses.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AICustomEvaluation.spec.criteria.acceptable
<sup><sup>[↩ Parent](#aicustomevaluationspeccriteria)</sup></sup>



Criteria and examples for acceptable responses.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>examples</b></td>
        <td>[]string</td>
        <td>
          Example conversations for this criterion.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>flags</b></td>
        <td>string</td>
        <td>
          Criterion flags.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AICustomEvaluation.spec.criteria.prohibited
<sup><sup>[↩ Parent](#aicustomevaluationspeccriteria)</sup></sup>



Criteria and examples for prohibited responses.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>examples</b></td>
        <td>[]string</td>
        <td>
          Example conversations for this criterion.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>flags</b></td>
        <td>string</td>
        <td>
          Criterion flags.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AICustomEvaluation.status
<sup><sup>[↩ Parent](#aicustomevaluation)</sup></sup>



AICustomEvaluationStatus defines the observed state of a AICustomEvaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#aicustomevaluationstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AICustomEvaluation.status.conditions[index]
<sup><sup>[↩ Parent](#aicustomevaluationstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## AIEvaluation
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






AIEvaluation is the Schema for the aievaluations API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>AIEvaluation</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#aievaluationspec">spec</a></b></td>
        <td>object</td>
        <td>
          AIEvaluationSpec defines the desired state of a AIEvaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aievaluationstatus">status</a></b></td>
        <td>object</td>
        <td>
          AIEvaluationStatus defines the observed state of a AIEvaluation.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AIEvaluation.spec
<sup><sup>[↩ Parent](#aievaluation)</sup></sup>



AIEvaluationSpec defines the desired state of a AIEvaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>application</b></td>
        <td>string</td>
        <td>
          Name of the AI application this evaluation belongs to.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: spec.application is immutable</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#aievaluationspecconfig">config</a></b></td>
        <td>object</td>
        <td>
          AI evaluation configuration.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.allowedTopics) ? 1 : 0) + (has(self.competition) ? 1 : 0) + (has(self.hallucinationCompleteness) ? 1 : 0) + (has(self.hallucinationContextAdherence) ? 1 : 0) + (has(self.hallucinationContextRelevance) ? 1 : 0) + (has(self.hallucinationCorrectness) ? 1 : 0) + (has(self.hallucinationTaskAdherence) ? 1 : 0) + (has(self.languageMismatch) ? 1 : 0) + (has(self.pii) ? 1 : 0) + (has(self.promptInjection) ? 1 : 0) + (has(self.restrictedTopics) ? 1 : 0) + (has(self.sexism) ? 1 : 0) + (has(self.sqlAllowedTables) ? 1 : 0) + (has(self.sqlHallucination) ? 1 : 0) + (has(self.sqlReadOnly) ? 1 : 0) + (has(self.sqlRestrictedTables) ? 1 : 0) + (has(self.toxicity) ? 1 : 0) == 1: Exactly one of the following AI evaluation configs must be set: allowedTopics, competition, hallucinationCompleteness, hallucinationContextAdherence, hallucinationContextRelevance, hallucinationCorrectness, hallucinationTaskAdherence, languageMismatch, pii, promptInjection, restrictedTopics, sexism, sqlAllowedTables, sqlHallucination, sqlReadOnly, sqlRestrictedTables, toxicity</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>subsystem</b></td>
        <td>string</td>
        <td>
          Subsystem within the application.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: spec.subsystem is immutable</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>target</b></td>
        <td>enum</td>
        <td>
          Target span content the evaluation runs against.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: spec.target is immutable</li>
            <i>Enum</i>: prompt, response<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          Score threshold. Must be between 0.0 and 1.0 inclusive.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>isEnabled</b></td>
        <td>boolean</td>
        <td>
          Whether the evaluation is active.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AIEvaluation.spec.config
<sup><sup>[↩ Parent](#aievaluationspec)</sup></sup>



AI evaluation configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#aievaluationspecconfigallowedtopics">allowedTopics</a></b></td>
        <td>object</td>
        <td>
          Configuration for the AllowedTopics evaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aievaluationspecconfigcompetition">competition</a></b></td>
        <td>object</td>
        <td>
          Configuration for the Competition evaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hallucinationCompleteness</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the HallucinationCompleteness evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hallucinationContextAdherence</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the HallucinationContextAdherence evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hallucinationContextRelevance</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the HallucinationContextRelevance evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hallucinationCorrectness</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the HallucinationCorrectness evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hallucinationTaskAdherence</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the HallucinationTaskAdherence evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>languageMismatch</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the LanguageMismatch evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aievaluationspecconfigpii">pii</a></b></td>
        <td>object</td>
        <td>
          Configuration for the PII evaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aievaluationspecconfigpromptinjection">promptInjection</a></b></td>
        <td>object</td>
        <td>
          Configuration for the PromptInjection evaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aievaluationspecconfigrestrictedtopics">restrictedTopics</a></b></td>
        <td>object</td>
        <td>
          Configuration for the RestrictedTopics evaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>sexism</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the Sexism evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aievaluationspecconfigsqlallowedtables">sqlAllowedTables</a></b></td>
        <td>object</td>
        <td>
          Configuration for the SqlAllowedTables evaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>sqlHallucination</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the SqlHallucination evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>sqlReadOnly</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the SqlReadOnly evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#aievaluationspecconfigsqlrestrictedtables">sqlRestrictedTables</a></b></td>
        <td>object</td>
        <td>
          Configuration for the SqlRestrictedTables evaluation.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>toxicity</b></td>
        <td>map[string]string</td>
        <td>
          Configuration for the Toxicity evaluation (no fields).<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AIEvaluation.spec.config.allowedTopics
<sup><sup>[↩ Parent](#aievaluationspecconfig)</sup></sup>



Configuration for the AllowedTopics evaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>topics</b></td>
        <td>[]string</td>
        <td>
          Topics considered allowed.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AIEvaluation.spec.config.competition
<sup><sup>[↩ Parent](#aievaluationspecconfig)</sup></sup>



Configuration for the Competition evaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>competitors</b></td>
        <td>[]string</td>
        <td>
          Competitor names to watch for.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AIEvaluation.spec.config.pii
<sup><sup>[↩ Parent](#aievaluationspecconfig)</sup></sup>



Configuration for the PII evaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>categories</b></td>
        <td>[]enum</td>
        <td>
          PII categories to detect.<br/>
          <br/>
            <i>Enum</i>: PHONE_NUMBER, EMAIL_ADDRESS, CREDIT_CARD, IBAN_CODE, US_SSN<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AIEvaluation.spec.config.promptInjection
<sup><sup>[↩ Parent](#aievaluationspecconfig)</sup></sup>



Configuration for the PromptInjection evaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>additionalContext</b></td>
        <td>string</td>
        <td>
          Additional context passed to the LLM evaluator.<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AIEvaluation.spec.config.restrictedTopics
<sup><sup>[↩ Parent](#aievaluationspecconfig)</sup></sup>



Configuration for the RestrictedTopics evaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>topics</b></td>
        <td>[]string</td>
        <td>
          Topics that should not appear.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AIEvaluation.spec.config.sqlAllowedTables
<sup><sup>[↩ Parent](#aievaluationspecconfig)</sup></sup>



Configuration for the SqlAllowedTables evaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>tables</b></td>
        <td>[]string</td>
        <td>
          SQL table names that are allowed.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AIEvaluation.spec.config.sqlRestrictedTables
<sup><sup>[↩ Parent](#aievaluationspecconfig)</sup></sup>



Configuration for the SqlRestrictedTables evaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>tables</b></td>
        <td>[]string</td>
        <td>
          SQL table names that are not allowed.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AIEvaluation.status
<sup><sup>[↩ Parent](#aievaluation)</sup></sup>



AIEvaluationStatus defines the observed state of a AIEvaluation.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#aievaluationstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AIEvaluation.status.conditions[index]
<sup><sup>[↩ Parent](#aievaluationstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## AlertScheduler
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






AlertScheduler is the Schema for the alertschedulers API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>AlertScheduler</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspec">spec</a></b></td>
        <td>object</td>
        <td>
          AlertSchedulerSpec defines the desired state of a AlertScheduler.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertschedulerstatus">status</a></b></td>
        <td>object</td>
        <td>
          AlertSchedulerStatus defines the observed state of a AlertScheduler.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec
<sup><sup>[↩ Parent](#alertscheduler)</sup></sup>



AlertSchedulerSpec defines the desired state of a AlertScheduler.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertschedulerspecfilter">filter</a></b></td>
        <td>object</td>
        <td>
          Alert scheduler rule protobuf.v1.filter.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.metaLabels) != has(self.alerts): Exactly one of metaLabels or alerts must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecschedule">schedule</a></b></td>
        <td>object</td>
        <td>
          Schedule.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.oneTime) != has(self.recurring): Exactly one of oneTime or recurring must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Whether this resource is enabled.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecmetalabelsindex">metaLabels</a></b></td>
        <td>[]object</td>
        <td>
          Metadata labels.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.filter
<sup><sup>[↩ Parent](#alertschedulerspec)</sup></sup>



Alert scheduler rule protobuf.v1.filter.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>whatExpression</b></td>
        <td>string</td>
        <td>
          Dataprime expression that filters the alerts by group-by values.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecfilteralertsindex">alerts</a></b></td>
        <td>[]object</td>
        <td>
          Alert unique ids.
It refers to a Alert custom resource through resourceRef.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecfiltermetalabelsindex">metaLabels</a></b></td>
        <td>[]object</td>
        <td>
          Meta labels.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.filter.alerts[index]
<sup><sup>[↩ Parent](#alertschedulerspecfilter)</sup></sup>



ResourceOnlyRef names a custom resource without a direct backend id option.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertschedulerspecfilteralertsindexresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.filter.alerts[index].resourceRef
<sup><sup>[↩ Parent](#alertschedulerspecfilteralertsindex)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.filter.metaLabels[index]
<sup><sup>[↩ Parent](#alertschedulerspecfilter)</sup></sup>



AlertSchedulerMetaLabelsProtobufV1MetaLabel is the meta_labels_protobuf.v1.MetaLabel object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule
<sup><sup>[↩ Parent](#alertschedulerspec)</sup></sup>



Schedule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          Schedule operation.<br/>
          <br/>
            <i>Enum</i>: mute, activate<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecscheduleonetime">oneTime</a></b></td>
        <td>object</td>
        <td>
          One time.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.endTime) != has(self.duration): Exactly one of endTime or duration must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecschedulerecurring">recurring</a></b></td>
        <td>object</td>
        <td>
          Recurring schedule that activates the alert scheduler rule on a repeating cadence.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.oneTime
<sup><sup>[↩ Parent](#alertschedulerspecschedule)</sup></sup>



One time.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>startTime</b></td>
        <td>string</td>
        <td>
          Start time.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timezone</b></td>
        <td>string</td>
        <td>
          Timezone.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecscheduleonetimeduration">duration</a></b></td>
        <td>object</td>
        <td>
          Duration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>endTime</b></td>
        <td>string</td>
        <td>
          End time.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.oneTime.duration
<sup><sup>[↩ Parent](#alertschedulerspecscheduleonetime)</sup></sup>



Duration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>forOver</b></td>
        <td>integer</td>
        <td>
          The for over.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>frequency</b></td>
        <td>enum</td>
        <td>
          Duration frequency.<br/>
          <br/>
            <i>Enum</i>: minutes, hours, days<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.recurring
<sup><sup>[↩ Parent](#alertschedulerspecschedule)</sup></sup>



Recurring schedule that activates the alert scheduler rule on a repeating cadence.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>always</b></td>
        <td>object</td>
        <td>
          Always.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecschedulerecurringdynamic">dynamic</a></b></td>
        <td>object</td>
        <td>
          Dynamic.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.recurring.dynamic
<sup><sup>[↩ Parent](#alertschedulerspecschedulerecurring)</sup></sup>



Dynamic.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertschedulerspecschedulerecurringdynamicfrequency">frequency</a></b></td>
        <td>object</td>
        <td>
          AlertSchedulerRecurringDynamicFrequency holds the frequency fields of the released CR.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>repeatEvery</b></td>
        <td>integer</td>
        <td>
          Interval multiplier controlling how often the rule recurs (e.g., every N days, weeks, or months).<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecschedulerecurringdynamictimeframe">timeFrame</a></b></td>
        <td>object</td>
        <td>
          Timeframe.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.endTime) != has(self.duration): Exactly one of endTime or duration must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>terminationDate</b></td>
        <td>string</td>
        <td>
          ISO 8601 date after which the recurring rule stops being applied.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.recurring.dynamic.frequency
<sup><sup>[↩ Parent](#alertschedulerspecschedulerecurringdynamic)</sup></sup>



AlertSchedulerRecurringDynamicFrequency holds the frequency fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>daily</b></td>
        <td>object</td>
        <td>
          Daily.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecschedulerecurringdynamicfrequencymonthly">monthly</a></b></td>
        <td>object</td>
        <td>
          Monthly.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecschedulerecurringdynamicfrequencyweekly">weekly</a></b></td>
        <td>object</td>
        <td>
          Weekly.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.recurring.dynamic.frequency.monthly
<sup><sup>[↩ Parent](#alertschedulerspecschedulerecurringdynamicfrequency)</sup></sup>



Monthly.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>days</b></td>
        <td>[]integer</td>
        <td>
          The days of month.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.recurring.dynamic.frequency.weekly
<sup><sup>[↩ Parent](#alertschedulerspecschedulerecurringdynamicfrequency)</sup></sup>



Weekly.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>days</b></td>
        <td>[]enum</td>
        <td>
          The days of week.
The API holds each name as an integer: Sunday=1, Monday=2, Tuesday=3, Wednesday=4, Thursday=5, Friday=6, Saturday=7.<br/>
          <br/>
            <i>Enum</i>: Sunday, Monday, Tuesday, Wednesday, Thursday, Friday, Saturday<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.recurring.dynamic.timeFrame
<sup><sup>[↩ Parent](#alertschedulerspecschedulerecurringdynamic)</sup></sup>



Timeframe.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>startTime</b></td>
        <td>string</td>
        <td>
          Start time.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timezone</b></td>
        <td>string</td>
        <td>
          Timezone.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertschedulerspecschedulerecurringdynamictimeframeduration">duration</a></b></td>
        <td>object</td>
        <td>
          Duration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>endTime</b></td>
        <td>string</td>
        <td>
          End time.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.schedule.recurring.dynamic.timeFrame.duration
<sup><sup>[↩ Parent](#alertschedulerspecschedulerecurringdynamictimeframe)</sup></sup>



Duration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>forOver</b></td>
        <td>integer</td>
        <td>
          The for over.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>frequency</b></td>
        <td>enum</td>
        <td>
          Duration frequency.<br/>
          <br/>
            <i>Enum</i>: minutes, hours, days<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertScheduler.spec.metaLabels[index]
<sup><sup>[↩ Parent](#alertschedulerspec)</sup></sup>



AlertSchedulerMetaLabelsProtobufV1MetaLabel is the meta_labels_protobuf.v1.MetaLabel object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.status
<sup><sup>[↩ Parent](#alertscheduler)</sup></sup>



AlertSchedulerStatus defines the observed state of a AlertScheduler.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertschedulerstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertScheduler.status.conditions[index]
<sup><sup>[↩ Parent](#alertschedulerstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## AlertSet
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






AlertSet is the Schema for the AlertSets API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>AlertSet</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspec">spec</a></b></td>
        <td>object</td>
        <td>
          AlertSetSpec defines a set of Coralogix alerts.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetstatus">status</a></b></td>
        <td>object</td>
        <td>
          AlertSetStatus defines the observed state of an AlertSet.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec
<sup><sup>[↩ Parent](#alertset)</sup></sup>



AlertSetSpec defines a set of Coralogix alerts.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindex">alerts</a></b></td>
        <td>[]object</td>
        <td>
          Alerts contains the alerts that this resource manages.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index]
<sup><sup>[↩ Parent](#alertsetspec)</sup></sup>



AlertSetItem defines one alert in an AlertSet.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Key is the stable identity of the alert in this AlertSet.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspec">spec</a></b></td>
        <td>object</td>
        <td>
          Spec defines the alert.<br/>
          <br/>
            <i>Validations</i>:<li>!has(self.alertType.logsImmediate) || !has(self.groupByKeys): groupByKeys is not supported for this alert type</li><li>!(self.phantomMode && has(self.notificationGroup)): Phantom alerts must not have a notification group set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec
<sup><sup>[↩ Parent](#alertsetspecalertsindex)</sup></sup>



Spec defines the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttype">alertType</a></b></td>
        <td>object</td>
        <td>
          AlertSpecAlertType holds the alertType fields of the released CR.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.logsImmediate) ? 1 : 0) + (has(self.tracingImmediate) ? 1 : 0) + (has(self.logsThreshold) ? 1 : 0) + (has(self.logsRatioThreshold) ? 1 : 0) + (has(self.logsTimeRelativeThreshold) ? 1 : 0) + (has(self.metricThreshold) ? 1 : 0) + (has(self.tracingThreshold) ? 1 : 0) + (has(self.flow) ? 1 : 0) + (has(self.logsAnomaly) ? 1 : 0) + (has(self.metricAnomaly) ? 1 : 0) + (has(self.logsNewValue) ? 1 : 0) + (has(self.logsUniqueCount) ? 1 : 0) + (has(self.sloThreshold) ? 1 : 0) + (has(self.analyticsResultCount) ? 1 : 0) + (has(self.analyticsThreshold) ? 1 : 0) <= 1: At most one of logsImmediate, tracingImmediate, logsThreshold, logsRatioThreshold, logsTimeRelativeThreshold, metricThreshold, tracingThreshold, flow, logsAnomaly, metricAnomaly, logsNewValue, logsUniqueCount, sloThreshold, analyticsResultCount, analyticsThreshold can be set</li><li>(has(self.logsImmediate) ? 1 : 0) + (has(self.logsThreshold) ? 1 : 0) + (has(self.logsRatioThreshold) ? 1 : 0) + (has(self.logsTimeRelativeThreshold) ? 1 : 0) + (has(self.metricThreshold) ? 1 : 0) + (has(self.tracingThreshold) ? 1 : 0) + (has(self.tracingImmediate) ? 1 : 0) + (has(self.flow) ? 1 : 0) + (has(self.logsAnomaly) ? 1 : 0) + (has(self.metricAnomaly) ? 1 : 0) + (has(self.logsNewValue) ? 1 : 0) + (has(self.logsUniqueCount) ? 1 : 0) + (has(self.sloThreshold) ? 1 : 0) + (has(self.analyticsResultCount) ? 1 : 0) + (has(self.analyticsThreshold) ? 1 : 0) == 1: Exactly one of logsImmediate, logsThreshold, logsRatioThreshold, logsTimeRelativeThreshold, metricThreshold, tracingThreshold, tracingImmediate, flow, logsAnomaly, metricAnomaly, logsNewValue, logsUniqueCount, sloThreshold, analyticsResultCount, analyticsThreshold must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          The name of the alert definition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority level of the alert<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
            <i>Default</i>: p5<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>accessPolicy</b></td>
        <td>string</td>
        <td>
          JSON string representing the access policy for this alert. When omitted, the policy is not managed and is left unchanged. Set to "" to keep the alert without a policy.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettings">caseSettings</a></b></td>
        <td>object</td>
        <td>
          Settings controlling how the alert interacts with cases. When omitted on create, defaults apply (case auto-resolve enabled, no enrichment queries, no case destinations). Replace is a full overwrite: omitting this field on replace resets any previously configured case settings to those defaults. In read responses, this field is absent when no case settings were configured, meaning those same defaults are in effect.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecdatasourcesindex">dataSources</a></b></td>
        <td>[]object</td>
        <td>
          The sources from which to sample logs<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          A detailed description of what the alert monitors and when it triggers<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Whether the alert is currently active and monitoring<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>entityLabels</b></td>
        <td>map[string]string</td>
        <td>
          Labels used to identify and categorize the alert entity<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupByKeys</b></td>
        <td>[]string</td>
        <td>
          Keys used to group and aggregate alert data<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecincidentssettings">incidentsSettings</a></b></td>
        <td>object</td>
        <td>
          Incident creation and management settings<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroup">notificationGroup</a></b></td>
        <td>object</td>
        <td>
          Primary notification group for alert events<br/>
          <br/>
            <i>Validations</i>:<li>!(has(self.destinations) && has(self.router)): At most one of Destinations or Router can be set.</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindex">notificationGroupExcess</a></b></td>
        <td>[]object</td>
        <td>
          Additional notification groups for alerts (deprecated)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>phantomMode</b></td>
        <td>boolean</td>
        <td>
          Whether the alert is in phantom mode (creating incidents or not)<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecschedule">schedule</a></b></td>
        <td>object</td>
        <td>
          Alert activity schedule. Will be activated all the time if not specified.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType
<sup><sup>[↩ Parent](#alertsetspecalertsindexspec)</sup></sup>



AlertSpecAlertType holds the alertType fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsresultcount">analyticsResultCount</a></b></td>
        <td>object</td>
        <td>
          Configuration for analytics result count alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsthreshold">analyticsThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for analytics threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeflow">flow</a></b></td>
        <td>object</td>
        <td>
          Configuration for flow-based alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomaly">logsAnomaly</a></b></td>
        <td>object</td>
        <td>
          Configuration for log-based anomaly detection alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsimmediate">logsImmediate</a></b></td>
        <td>object</td>
        <td>
          Configuration for immediate log-based alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvalue">logsNewValue</a></b></td>
        <td>object</td>
        <td>
          Configuration for alerts triggered by new log values<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothreshold">logsRatioThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for log-based ratio threshold alerts<br/>
          <br/>
            <i>Validations</i>:<li>!has(self.undetectedValuesManagement) || self.rules.exists(r, r.condition.conditionType == 'lessThan'): undetectedValuesManagement requires at least one rule with a lessThan condition</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthreshold">logsThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for log-based threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethreshold">logsTimeRelativeThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for time-relative log threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecount">logsUniqueCount</a></b></td>
        <td>object</td>
        <td>
          Configuration for alerts based on unique log value counts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricanomaly">metricAnomaly</a></b></td>
        <td>object</td>
        <td>
          Configuration for metric-based anomaly detection alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthreshold">metricThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for metric-based threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothreshold">sloThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for SLO-based alerts<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.errorBudget) ? 1 : 0) + (has(self.burnRate) ? 1 : 0) == 1: Exactly one of errorBudget, burnRate must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediate">tracingImmediate</a></b></td>
        <td>object</td>
        <td>
          Configuration for immediate tracing-based alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthreshold">tracingThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for tracing-based threshold alerts<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsResultCount
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for analytics result count alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsresultcountdataprimequery">dataprimeQuery</a></b></td>
        <td>object</td>
        <td>
          The DataPrime query to evaluate<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeframeMinutes</b></td>
        <td>integer</td>
        <td>
          The evaluation window duration in minutes<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 1<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 0<br/>
            <i>Maximum</i>: 1.08e+07<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>evaluationPeriodMinutes</b></td>
        <td>integer</td>
        <td>
          How often the alert is evaluated, in minutes. Optional: when omitted on create or replace, the value is min(10, timeframeMinutes). May exceed timeframeMinutes, in which case data between evaluations is not covered by any evaluation.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsresultcountnodatapolicy">noDataPolicy</a></b></td>
        <td>object</td>
        <td>
          Configuration for how to treat and what state to give to an alert with no data<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          The comparison operator applied to the row count of every rule. With grouping, rows are counted per group.<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan, moreThanOrEquals, lessThanOrEquals, equals, notEquals<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsresultcountrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The per-priority trigger rules. Each rule compares the number of result rows meeting its condition to its count threshold. When several rules hold for the same result, the highest priority wins. When omitted or empty, the alert has one rule at its own priority with a count threshold of 0.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsResultCount.dataprimeQuery
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsresultcount)</sup></sup>



The DataPrime query to evaluate

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          The DataPrime query string<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsResultCount.noDataPolicy
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsresultcount)</sup></sup>



Configuration for how to treat and what state to give to an alert with no data

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          The state to which the alert falls back to when theres no data (replaces UndetectedValuesManagement - this feature is being released gradually and might not be available for all customers yet)<br/>
          <br/>
            <i>Enum</i>: ok, alerting, keepLast, noData<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRetireSeconds</b></td>
        <td>integer</td>
        <td>
          The timeframe in seconds for auto retiring values that were detected as no-data. accepts only multiples of 60 seconds<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsResultCount.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsresultcount)</sup></sup>



AlertAnalyticsResultCountRule is the AnalyticsResultCountRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsresultcountrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          Which result rows the rule counts and the count it is compared against. When omitted, every result row counts and the count threshold is 0.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsresultcountrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The priority the alert triggers at when the rule holds. A rule that sets no priority triggers at P5, the lowest.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsResultCount.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsresultcountrulesindex)</sup></sup>



Which result rows the rule counts and the count it is compared against. When omitted, every result row counts and the count threshold is 0.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>countThreshold</b></td>
        <td>integer</td>
        <td>
          The number of result rows meeting the rule that the alert's operator compares against. With the default operator the rule triggers when more rows than this meet it. When omitted, 0.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>expression</b></td>
        <td>string</td>
        <td>
          A DataPrime boolean expression over the columns of the query result. Only rows it holds for are counted. When omitted or empty, every result row counts.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsResultCount.rules[index].override
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsresultcountrulesindex)</sup></sup>



The priority the alert triggers at when the rule holds. A rule that sets no priority triggers at P5, the lowest.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsThreshold
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for analytics threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsthresholddataprimequery">dataprimeQuery</a></b></td>
        <td>object</td>
        <td>
          The DataPrime query to evaluate<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsthresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The per-priority threshold rules<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeframeMinutes</b></td>
        <td>integer</td>
        <td>
          The evaluation window duration in minutes<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 1<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 0<br/>
            <i>Maximum</i>: 1.08e+07<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>evaluationPeriodMinutes</b></td>
        <td>integer</td>
        <td>
          How often the alert is evaluated, in minutes. Optional: when omitted on create or replace, the value is min(10, timeframeMinutes). May exceed timeframeMinutes, in which case data between evaluations is not covered by any evaluation.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsthresholdnodatapolicy">noDataPolicy</a></b></td>
        <td>object</td>
        <td>
          Configuration for how to treat and what state to give to an alert with no data<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          The comparison operator applied to all threshold rules<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan, moreThanOrEquals, lessThanOrEquals, equals, notEquals<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>targetColumn</b></td>
        <td>string</td>
        <td>
          The name of the numeric result column to compare<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>useRowsAsPermutations</b></td>
        <td>boolean</td>
        <td>
          Deprecated: the service derives this value from the DataPrime query. Whether each result row is treated as a separate permutation. When omitted, it is true when the query has group-by keys (for example `groupby`) and false otherwise. A sent value that disagrees with the query is rejected.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsThreshold.dataprimeQuery
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsthreshold)</sup></sup>



The DataPrime query to evaluate

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          The DataPrime query string<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsThreshold.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsthreshold)</sup></sup>



AlertAnalyticsThresholdRule is the AnalyticsThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsthresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the threshold rule<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeanalyticsthresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsthresholdrulesindex)</sup></sup>



The condition for the threshold rule

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value to compare against<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsthresholdrulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.analyticsThreshold.noDataPolicy
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeanalyticsthreshold)</sup></sup>



Configuration for how to treat and what state to give to an alert with no data

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          The state to which the alert falls back to when theres no data (replaces UndetectedValuesManagement - this feature is being released gradually and might not be available for all customers yet)<br/>
          <br/>
            <i>Enum</i>: ok, alerting, keepLast, noData<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRetireSeconds</b></td>
        <td>integer</td>
        <td>
          The timeframe in seconds for auto retiring values that were detected as no-data. accepts only multiples of 60 seconds<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.flow
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for flow-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enforceSuppression</b></td>
        <td>boolean</td>
        <td>
          The enforce suppression.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeflowstagesindex">stages</a></b></td>
        <td>[]object</td>
        <td>
          The stages of the flow alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.flow.stages[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeflow)</sup></sup>



AlertFlowStages is the FlowStages object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestype">flowStagesType</a></b></td>
        <td>object</td>
        <td>
          The flow stages groups.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeframeMs</b></td>
        <td>integer</td>
        <td>
          The timeframe ms.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeframeType</b></td>
        <td>enum</td>
        <td>
          The type of timeframe for the flow alert.<br/>
          <br/>
            <i>Enum</i>: unspecified, upTo<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.flow.stages[index].flowStagesType
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeflowstagesindex)</sup></sup>



The flow stages groups.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindex">groups</a></b></td>
        <td>[]object</td>
        <td>
          List of groups.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.flow.stages[index].flowStagesType.groups[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestype)</sup></sup>



AlertFlowStagesGroup is the FlowStagesGroup object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindex">alertDefs</a></b></td>
        <td>[]object</td>
        <td>
          The alert definitions for the flow stage group.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>alertsOp</b></td>
        <td>enum</td>
        <td>
          The logical operation to apply to the alerts in the group.<br/>
          <br/>
            <i>Enum</i>: and, or<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>nextOp</b></td>
        <td>enum</td>
        <td>
          The logical operation to apply to the next stage.<br/>
          <br/>
            <i>Enum</i>: and, or<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.flow.stages[index].flowStagesType.groups[index].alertDefs[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindex)</sup></sup>



AlertFlowStagesGroupsAlertDefs is the FlowStagesGroupsAlertDefs object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertref">alertRef</a></b></td>
        <td>object</td>
        <td>
          The alert definition ID
It refers to a Alert by backend id, backend name, or custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>not</b></td>
        <td>boolean</td>
        <td>
          Whether to negate the alert definition or not.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.flow.stages[index].flowStagesType.groups[index].alertDefs[index].alertRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindex)</sup></sup>



The alert definition ID
It refers to a Alert by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertrefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) != has(self.name): One of id or name is required</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertrefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.flow.stages[index].flowStagesType.groups[index].alertDefs[index].alertRef.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.flow.stages[index].flowStagesType.groups[index].alertDefs[index].alertRef.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for log-based anomaly detection alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalyrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the log anomaly alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalyanomalyalertsettings">anomalyAlertSettings</a></b></td>
        <td>object</td>
        <td>
          Anomaly alert settings configuration<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalylogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          Filter configuration for log-based alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The filter to specify which fields to include in the notification payload<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomaly)</sup></sup>



AlertLogsAnomalyRule is the LogsAnomalyRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalyrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the threshold alert<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomalyrulesindex)</sup></sup>



The condition for the threshold alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minimumThreshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalyrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThanUsual<br/>
            <i>Default</i>: moreThanUsual<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomalyrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.anomalyAlertSettings
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomaly)</sup></sup>



Anomaly alert settings configuration

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>percentageOfDeviation</b></td>
        <td>int or string</td>
        <td>
          The percentage of deviation from the baseline for triggering the alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.logsFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomaly)</sup></sup>



Filter configuration for log-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalylogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomalylogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalylogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomalylogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalylogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsanomalylogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomalylogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsAnomaly.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsanomalylogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsImmediate
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for immediate log-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsimmediatelogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for immediate alerts.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The notification payload filter.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsImmediate.logsFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsimmediate)</sup></sup>



The filter to match log entries for immediate alerts.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsimmediatelogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsImmediate.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsimmediatelogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsimmediatelogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsImmediate.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsimmediatelogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsimmediatelogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsimmediatelogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsImmediate.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsimmediatelogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsImmediate.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsimmediatelogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for alerts triggered by new log values

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvaluerulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the log new value alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The filter to specify which fields to include in the notification payload.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue.logsFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsnewvalue)</sup></sup>



The filter to match log entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsnewvalue)</sup></sup>



AlertLogsNewValueRule is the LogsNewValueRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvaluerulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for detecting new values in logs.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsnewvaluerulesindex)</sup></sup>



The condition for detecting new values in logs.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>keypathToTrack</b></td>
        <td>string</td>
        <td>
          The keypath to track for new values<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsnewvaluerulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for detecting new values<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsNewValue.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsnewvaluerulesindexcondition)</sup></sup>



The time window for detecting new values

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 12h, 24h, 48h, 72h, 1w, 1mo, 2mo, 3mo<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for log-based ratio threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholddenominator">denominator</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the denominator of the ratio<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>denominatorAlias</b></td>
        <td>string</td>
        <td>
          The alias for the denominator filter, used for display purposes<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdnumerator">numerator</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the numerator of the ratio<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>numeratorAlias</b></td>
        <td>string</td>
        <td>
          The alias for the numerator filter, used for display purposes<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the ratio alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupByFor</b></td>
        <td>enum</td>
        <td>
          The group by settings for the numerator and denominator filters<br/>
          <br/>
            <i>Enum</i>: both, numeratorOnly, denominatorOnly<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ignoreInfinity</b></td>
        <td>boolean</td>
        <td>
          The configuration for ignoring infinity values in the ratio<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The notification payload filter.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdundetectedvaluesmanagement">undetectedValuesManagement</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling the undetected values in the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.denominator
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothreshold)</sup></sup>



The filter to match log entries for the denominator of the ratio

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholddenominatorsimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.denominator.simpleFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholddenominator)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholddenominatorsimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.denominator.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholddenominatorsimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholddenominatorsimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholddenominatorsimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.denominator.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholddenominatorsimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.denominator.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholddenominatorsimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.numerator
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothreshold)</sup></sup>



The filter to match log entries for the numerator of the ratio

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdnumeratorsimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.numerator.simpleFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholdnumerator)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.numerator.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholdnumeratorsimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.numerator.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.numerator.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothreshold)</sup></sup>



AlertLogsRatioRules is the LogsRatioRules object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the ratio alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholdrulesindex)</sup></sup>



The condition for the ratio alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsratiothresholdrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholdrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          Specifies the time window for the ratio alert<br/>
          <br/>
            <i>Enum</i>: 5m, 10m, 15m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothresholdrulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsRatioThreshold.undetectedValuesManagement
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsratiothreshold)</sup></sup>



Configuration for handling the undetected values in the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoRetireTimeframe</b></td>
        <td>enum</td>
        <td>
          The timeframe for auto-retiring the alert when undetected values are detected<br/>
          <br/>
            <i>Enum</i>: never, 5m, 10m, 1h, 2h, 6h, 12h, 24h<br/>
            <i>Default</i>: never<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>triggerUndetectedValues</b></td>
        <td>boolean</td>
        <td>
          Should trigger the alert when undetected values are detected<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for log-based threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the threshold alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdlogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdnodatapolicy">noDataPolicy</a></b></td>
        <td>object</td>
        <td>
          User configuration to decide how to treat and what state to give to an alert with no data. Applies only when the alert's alertDefProperties.groupByKeys contains at least one key: an alert without group-by keys evaluates a time window with no matching logs as a count of 0 against its threshold, whatever this policy says.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The filter to specify which fields to include in the notification payload<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdundetectedvaluesmanagement">undetectedValuesManagement</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling the undetected values in the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthreshold)</sup></sup>



AlertLogsThresholdRule is the LogsThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the threshold alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthresholdrulesindex)</sup></sup>



The condition for the threshold alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>logsThresholdConditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan, equals, notEquals<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthresholdrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthresholdrulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.logsFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthreshold)</sup></sup>



The filter to match log entries for threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdlogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthresholdlogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdlogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthresholdlogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdlogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsthresholdlogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthresholdlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthresholdlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.noDataPolicy
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthreshold)</sup></sup>



User configuration to decide how to treat and what state to give to an alert with no data. Applies only when the alert's alertDefProperties.groupByKeys contains at least one key: an alert without group-by keys evaluates a time window with no matching logs as a count of 0 against its threshold, whatever this policy says.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          The state to which the alert falls back to when theres no data (replaces UndetectedValuesManagement - this feature is being released gradually and might not be available for all customers yet)<br/>
          <br/>
            <i>Enum</i>: ok, alerting, keepLast, noData<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRetireSeconds</b></td>
        <td>integer</td>
        <td>
          The timeframe in seconds for auto retiring values that were detected as no-data. accepts only multiples of 60 seconds<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsThreshold.undetectedValuesManagement
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsthreshold)</sup></sup>



Configuration for handling the undetected values in the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoRetireTimeframe</b></td>
        <td>enum</td>
        <td>
          The timeframe for auto-retiring the alert when undetected values are detected<br/>
          <br/>
            <i>Enum</i>: never, 5m, 10m, 1h, 2h, 6h, 12h, 24h<br/>
            <i>Default</i>: never<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>triggerUndetectedValues</b></td>
        <td>boolean</td>
        <td>
          Should trigger the alert when undetected values are detected<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for time-relative log threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>ignoreInfinity</b></td>
        <td>boolean</td>
        <td>
          Ignore infinity values in the alert<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the time-relative alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The notification payload filter.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdundetectedvaluesmanagement">undetectedValuesManagement</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling the undetected values in the alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.logsFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethreshold)</sup></sup>



The filter to match log entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethreshold)</sup></sup>



AlertLogsTimeRelativeRule is the LogsTimeRelativeRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the time-relative alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogstimerelativethresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethresholdrulesindex)</sup></sup>



The condition for the time-relative alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>comparedTo</b></td>
        <td>enum</td>
        <td>
          The time frame to compare the current value against<br/>
          <br/>
            <i>Enum</i>: previousHour, sameHourYesterday, sameHourLastWeek, yesterday, sameDayLastWeek, sameDayLastMonth<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethresholdrulesindex)</sup></sup>



The override settings for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsTimeRelativeThreshold.undetectedValuesManagement
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogstimerelativethreshold)</sup></sup>



Configuration for handling the undetected values in the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoRetireTimeframe</b></td>
        <td>enum</td>
        <td>
          The timeframe for auto-retiring the alert when undetected values are detected<br/>
          <br/>
            <i>Enum</i>: never, 5m, 10m, 1h, 2h, 6h, 12h, 24h<br/>
            <i>Default</i>: never<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>triggerUndetectedValues</b></td>
        <td>boolean</td>
        <td>
          Should trigger the alert when undetected values are detected<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for alerts based on unique log value counts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecountrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the log unique count alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>uniqueCountKeypath</b></td>
        <td>string</td>
        <td>
          The keypath in the logs to be used for unique count<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>maxUniqueCountPerGroupByKey</b></td>
        <td>integer</td>
        <td>
          The maximum unique count per group by key<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The filter to specify which fields to include in the notification payload<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount.logsFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsuniquecount)</sup></sup>



The filter to match log entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsuniquecount)</sup></sup>



AlertLogsUniqueCountRule is the LogsUniqueCountRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecountrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for detecting unique counts in logs.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsuniquecountrulesindex)</sup></sup>



The condition for detecting unique counts in logs.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>threshold</b></td>
        <td>integer</td>
        <td>
          The maximum unique count<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypelogsuniquecountrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the unique count alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.logsUniqueCount.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypelogsuniquecountrulesindexcondition)</sup></sup>



The time window for the unique count alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 1m, 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricAnomaly
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for metric-based anomaly detection alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricanomalymetricfilter">metricFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match metric entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricanomalyrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the metric anomaly alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricanomalyanomalyalertsettings">anomalyAlertSettings</a></b></td>
        <td>object</td>
        <td>
          Configuration for anomaly alert settings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricAnomaly.metricFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricanomaly)</sup></sup>



The filter to match metric entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>promql</b></td>
        <td>string</td>
        <td>
          A PromQL filter for metrics<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricAnomaly.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricanomaly)</sup></sup>



AlertMetricAnomalyRule is the MetricAnomalyRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricanomalyrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the metric anomaly alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricAnomaly.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricanomalyrulesindex)</sup></sup>



The condition for the metric anomaly alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert.<br/>
          <br/>
            <i>Enum</i>: moreThanUsual, lessThanUsual<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>forOverPct</b></td>
        <td>integer</td>
        <td>
          The percentage of the metric that must exceed the threshold to trigger the alert<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Maximum</i>: 100<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>minNonNullValuesPct</b></td>
        <td>integer</td>
        <td>
          The percentage of non-null values required to trigger the alert<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Maximum</i>: 100<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricanomalyrulesindexconditionofthelast">ofTheLast</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.dynamicDuration) ? 1 : 0) + (has(self.specificValue) ? 1 : 0) == 1: Exactly one of dynamicDuration, specificValue must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricAnomaly.rules[index].condition.ofTheLast
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricanomalyrulesindexcondition)</sup></sup>



The time window for the alert condition.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dynamicDuration</b></td>
        <td>string</td>
        <td>
          The time window as a dynamic value<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          The time window as a specific value<br/>
          <br/>
            <i>Enum</i>: 1m, 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricAnomaly.anomalyAlertSettings
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricanomaly)</sup></sup>



Configuration for anomaly alert settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>percentageOfDeviation</b></td>
        <td>int or string</td>
        <td>
          The percentage of deviation from the baseline for triggering the alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for metric-based threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthresholdmetricfilter">metricFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match metric entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthresholdmissingvalues">missingValues</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling missing values in the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the metric threshold alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthresholdnodatapolicy">noDataPolicy</a></b></td>
        <td>object</td>
        <td>
          User configuration to decide how to treat and what state to give to an alert with no data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthresholdundetectedvaluesmanagement">undetectedValuesManagement</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling undetected values in the alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold.metricFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricthreshold)</sup></sup>



The filter to match metric entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>promql</b></td>
        <td>string</td>
        <td>
          A PromQL filter for metrics<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold.missingValues
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricthreshold)</sup></sup>



Configuration for handling missing values in the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minNonNullValuesPct</b></td>
        <td>integer</td>
        <td>
          If set, specifies the minimum percentage of non-null values required for the alert to be triggered<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Maximum</i>: 100<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>replaceWithZero</b></td>
        <td>boolean</td>
        <td>
          If set to true, missing values will be replaced with zero<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricthreshold)</sup></sup>



AlertMetricThresholdRule is the MetricThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the metric threshold alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          Alert override settings<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricthresholdrulesindex)</sup></sup>



The condition for the metric threshold alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of the alert condition<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan, moreThanOrEquals, lessThanOrEquals, equals, notEquals<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>forOverPct</b></td>
        <td>integer</td>
        <td>
          The percentage of values that must exceed the threshold to trigger the alert<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Maximum</i>: 100<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypemetricthresholdrulesindexconditionofthelast">ofTheLast</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.dynamicDuration) ? 1 : 0) + (has(self.specificValue) ? 1 : 0) == 1: Exactly one of dynamicDuration, specificValue must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold.rules[index].condition.ofTheLast
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricthresholdrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dynamicDuration</b></td>
        <td>string</td>
        <td>
          The time window as a dynamic value<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          The time window as a specific value<br/>
          <br/>
            <i>Enum</i>: 1m, 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricthresholdrulesindex)</sup></sup>



Alert override settings

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold.noDataPolicy
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricthreshold)</sup></sup>



User configuration to decide how to treat and what state to give to an alert with no data.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          The state to which the alert falls back to when theres no data (replaces UndetectedValuesManagement - this feature is being released gradually and might not be available for all customers yet)<br/>
          <br/>
            <i>Enum</i>: ok, alerting, keepLast, noData<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRetireSeconds</b></td>
        <td>integer</td>
        <td>
          The timeframe in seconds for auto retiring values that were detected as no-data. accepts only multiples of 60 seconds<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.metricThreshold.undetectedValuesManagement
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypemetricthreshold)</sup></sup>



Configuration for handling undetected values in the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoRetireTimeframe</b></td>
        <td>enum</td>
        <td>
          The timeframe for auto-retiring the alert when undetected values are detected<br/>
          <br/>
            <i>Enum</i>: never, 5m, 10m, 1h, 2h, 6h, 12h, 24h<br/>
            <i>Default</i>: never<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>triggerUndetectedValues</b></td>
        <td>boolean</td>
        <td>
          Should trigger the alert when undetected values are detected<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for SLO-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdslodefinition">sloDefinition</a></b></td>
        <td>object</td>
        <td>
          SLO definition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnrate">burnRate</a></b></td>
        <td>object</td>
        <td>
          Burn rate threshold<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholderrorbudget">errorBudget</a></b></td>
        <td>object</td>
        <td>
          Error budget threshold<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.sloDefinition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothreshold)</sup></sup>



SLO definition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdslodefinitionsloref">sloRef</a></b></td>
        <td>object</td>
        <td>
          The SLO ID
It refers to a SLO by backend id, backend name, or custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.sloDefinition.sloRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdslodefinition)</sup></sup>



The SLO ID
It refers to a SLO by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdslodefinitionslorefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) != has(self.name): One of id or name is required</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdslodefinitionslorefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.sloDefinition.sloRef.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdslodefinitionsloref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.sloDefinition.sloRef.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdslodefinitionsloref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothreshold)</sup></sup>



Burn rate threshold

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnraterulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the burn rate threshold<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnratetype">type</a></b></td>
        <td>object</td>
        <td>
          AlertBurnRateThresholdType holds the type fields of the released CR.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.dual) ? 1 : 0) + (has(self.single) ? 1 : 0) == 1: Exactly one of dual, single must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdburnrate)</sup></sup>



AlertSloThresholdRule is the SloThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnraterulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition for the SLO threshold rule<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnraterulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdburnraterulesindex)</sup></sup>



Condition for the SLO threshold rule

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          Threshold value.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate.rules[index].override
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdburnraterulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate.type
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdburnrate)</sup></sup>



AlertBurnRateThresholdType holds the type fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnratetypedual">dual</a></b></td>
        <td>object</td>
        <td>
          Burn rate type dual<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnratetypesingle">single</a></b></td>
        <td>object</td>
        <td>
          Burn rate type single<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate.type.dual
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdburnratetype)</sup></sup>



Burn rate type dual

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnratetypedualtimeduration">timeDuration</a></b></td>
        <td>object</td>
        <td>
          Configuration for time duration<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate.type.dual.timeDuration
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdburnratetypedual)</sup></sup>



Configuration for time duration

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>duration</b></td>
        <td>integer</td>
        <td>
          The duration value<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>unit</b></td>
        <td>enum</td>
        <td>
          The unit of the duration<br/>
          <br/>
            <i>Enum</i>: unspecified, hours<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate.type.single
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdburnratetype)</sup></sup>



Burn rate type single

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholdburnratetypesingletimeduration">timeDuration</a></b></td>
        <td>object</td>
        <td>
          Configuration for time duration<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.burnRate.type.single.timeDuration
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholdburnratetypesingle)</sup></sup>



Configuration for time duration

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>duration</b></td>
        <td>integer</td>
        <td>
          The duration value<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>unit</b></td>
        <td>enum</td>
        <td>
          The unit of the duration<br/>
          <br/>
            <i>Enum</i>: unspecified, hours<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.errorBudget
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothreshold)</sup></sup>



Error budget threshold

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholderrorbudgetrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the error budget threshold<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.errorBudget.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholderrorbudget)</sup></sup>



AlertSloThresholdRule is the SloThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholderrorbudgetrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition for the SLO threshold rule<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypeslothresholderrorbudgetrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.errorBudget.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholderrorbudgetrulesindex)</sup></sup>



Condition for the SLO threshold rule

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          Threshold value.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.sloThreshold.errorBudget.rules[index].override
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypeslothresholderrorbudgetrulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for immediate tracing-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          Notification payload field filter<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfilter">tracingFilter</a></b></td>
        <td>object</td>
        <td>
          A filter to match trace entries for immediate alerts<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediate)</sup></sup>



A filter to match trace entries for immediate alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimple">simple</a></b></td>
        <td>object</td>
        <td>
          Simple filter using latency threshold and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter.simple
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediatetracingfilter)</sup></sup>



Simple filter using latency threshold and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>latencyThresholdMs</b></td>
        <td>integer</td>
        <td>
          The latency threshold to filter traces in milliseconds<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters">tracingLabelFilters</a></b></td>
        <td>object</td>
        <td>
          Trace label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimple)</sup></sup>



Trace label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by application names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersoperationnameindex">operationName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by operation names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersservicenameindex">serviceName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by service names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersspanfieldsindex">spanFields</a></b></td>
        <td>[]object</td>
        <td>
          Filter by span fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by subsystem names<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.operationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.serviceName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.spanFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingSpanFieldsFilterType is the TracingSpanFieldsFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersspanfieldsindexfiltertype">filterType</a></b></td>
        <td>object</td>
        <td>
          The FilterType to filter by.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the span field to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.spanFields[index].filterType
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersspanfieldsindex)</sup></sup>



The FilterType to filter by.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttype)</sup></sup>



Configuration for tracing-based threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the trace threshold alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          Notification payload field filter<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfilter">tracingFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match trace entries for the alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthreshold)</sup></sup>



AlertTracingThresholdRule is the TracingThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the threshold alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdrulesindex)</sup></sup>



The condition for the threshold alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>spanAmount</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThan<br/>
            <i>Default</i>: moreThan<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthreshold)</sup></sup>



The filter to match trace entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimple">simple</a></b></td>
        <td>object</td>
        <td>
          Simple filter using latency threshold and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter.simple
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdtracingfilter)</sup></sup>



Simple filter using latency threshold and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>latencyThresholdMs</b></td>
        <td>integer</td>
        <td>
          The latency threshold to filter traces in milliseconds<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters">tracingLabelFilters</a></b></td>
        <td>object</td>
        <td>
          Trace label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimple)</sup></sup>



Trace label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by application names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersoperationnameindex">operationName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by operation names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersservicenameindex">serviceName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by service names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersspanfieldsindex">spanFields</a></b></td>
        <td>[]object</td>
        <td>
          Filter by span fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by subsystem names<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.operationName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.serviceName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.spanFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingSpanFieldsFilterType is the TracingSpanFieldsFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersspanfieldsindexfiltertype">filterType</a></b></td>
        <td>object</td>
        <td>
          The FilterType to filter by.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the span field to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.spanFields[index].filterType
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersspanfieldsindex)</sup></sup>



The FilterType to filter by.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings
<sup><sup>[↩ Parent](#alertsetspecalertsindexspec)</sup></sup>



Settings controlling how the alert interacts with cases. When omitted on create, defaults apply (case auto-resolve enabled, no enrichment queries, no case destinations). Replace is a full overwrite: omitting this field on replace resets any previously configured case settings to those defaults. In read responses, this field is absent when no case settings were configured, meaning those same defaults are in effect.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoResolveMode</b></td>
        <td>enum</td>
        <td>
          Controls whether the associated case is automatically resolved when the alert resolves. Defaults to enabled when unspecified.<br/>
          <br/>
            <i>Enum</i>: enabled, disabled<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsdestinationsindex">destinations</a></b></td>
        <td>[]object</td>
        <td>
          Destinations notified about the cases opened by this alert. Independent of notificationGroup.destinations: both are delivered. Replace is a full overwrite: omitting destinations removes any previously configured case destinations.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsenrichmentqueriesindex">enrichmentQueries</a></b></td>
        <td>[]object</td>
        <td>
          Queries used to enrich the case created by this alert<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsoverrides">overrides</a></b></td>
        <td>object</td>
        <td>
          Case settings that this alert sets for the cases that it creates. When omitted, the company case settings apply. Replace is a full overwrite: omitting overrides removes the overrides.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.destinations[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettings)</sup></sup>



AlertDefCaseDestination is the AlertDefCaseDestination object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>condition</b></td>
        <td>string</td>
        <td>
          Notification Center routing condition, rendered to true or false against the case notification context to decide whether this destination is notified. Use "true" to notify on every case notification; otherwise filter on caseMetadata.notificationReason (for example caseActivated, caseResolved, casePriorityChanged, caseUnacknowledged). The expression syntax is documented with Notification Center routing conditions.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsdestinationsindexconnector">connector</a></b></td>
        <td>object</td>
        <td>
          ID of the Notification Center connector to notify. The connector must support the CASES entity type; list compatible connectors with GET /notifications/notification-center/v1/connectors?supported_by_entity_type=CASES.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsdestinationsindexconnectorconfigoverridesindex">connectorConfigOverrides</a></b></td>
        <td>[]object</td>
        <td>
          Per-destination overrides of the connector configuration. Each item names one connector config field and a template that replaces the connector's value for this destination only. Only fields that the connector's schema marks as rendered (templated) can be overridden, for example Slack `channel`, email `emailAddresses`, PagerDuty `integrationKey`, and generic HTTPS `url`, `additionalHeaders`, and `additionalBodyFields`; any other field, an unknown field, a value of the wrong type, or a template that does not render is rejected with 400. Templates are rendered against the case notification context. Each `fieldName` must be non-empty and may appear at most once per destination; an omitted `template` is treated as an empty template. Overrides are not part of a destination's identity: two destinations with the same `connectorId`, `presetId`, and `condition` are rejected as duplicates even when their overrides differ. An empty or omitted list means no overrides: the connector's own configuration is used. Replace is a full overwrite: omitting the list removes any previously configured overrides. Order is not significant: reads return the overrides sorted by `fieldName`, each template exactly as sent, and return an empty list when the destination has no overrides.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsdestinationsindexpreset">preset</a></b></td>
        <td>object</td>
        <td>
          Optional Notification Center preset ID used to render the notification. The preset must be defined for the CASES entity type and for the selected connector's type; list compatible presets with GET /notifications/notification-center/v1/presets:summariesList?entity_type=CASES&connector_type=<type>. When omitted, the connector type's default preset is used.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.destinations[index].connector
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsdestinationsindex)</sup></sup>



ID of the Notification Center connector to notify. The connector must support the CASES entity type; list compatible connectors with GET /notifications/notification-center/v1/connectors?supported_by_entity_type=CASES.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsdestinationsindexconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsdestinationsindexconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.destinations[index].connector.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsdestinationsindexconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.destinations[index].connector.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsdestinationsindexconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.destinations[index].connectorConfigOverrides[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsdestinationsindex)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.destinations[index].preset
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsdestinationsindex)</sup></sup>



Optional Notification Center preset ID used to render the notification. The preset must be defined for the CASES entity type and for the selected connector's type; list compatible presets with GET /notifications/notification-center/v1/presets:summariesList?entity_type=CASES&connector_type=<type>. When omitted, the connector type's default preset is used.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsdestinationsindexpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsdestinationsindexpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.destinations[index].preset.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsdestinationsindexpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.destinations[index].preset.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsdestinationsindexpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.enrichmentQueries[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettings)</sup></sup>



AlertDefCaseEnrichmentQuery is the AlertDefCaseEnrichmentQuery object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          The enrichment query string<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>enum</td>
        <td>
          The query language of the enrichment query. Defaults to DataPrime when omitted.<br/>
          <br/>
            <i>Enum</i>: dataprime<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.overrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettings)</sup></sup>



Case settings that this alert sets for the cases that it creates. When omitted, the company case settings apply. Replace is a full overwrite: omitting overrides removes the overrides.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsoverrideskpi">kpi</a></b></td>
        <td>object</td>
        <td>
          KPI thresholds for the cases that this alert creates. When omitted, the company KPI settings apply. When present, the value replaces the company KPI settings as a whole for these cases. An empty thresholds list turns off all KPI timers of these cases.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsoverridespriorityescalation">priorityEscalation</a></b></td>
        <td>object</td>
        <td>
          Priority escalation settings for the cases that this alert creates. When omitted, the company priority escalation settings apply. When present, the value replaces the company settings as a whole for these cases. enabled set to false turns off escalation for these cases.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.overrides.kpi
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsoverrides)</sup></sup>



KPI thresholds for the cases that this alert creates. When omitted, the company KPI settings apply. When present, the value replaces the company KPI settings as a whole for these cases. An empty thresholds list turns off all KPI timers of these cases.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsoverrideskpithresholdsindex">thresholds</a></b></td>
        <td>[]object</td>
        <td>
          KPI thresholds. At most one entry for each type and priority. For each priority, the time to acknowledge must be less than or equal to the time to resolve. An empty or omitted list turns off all KPI timers of these cases.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.overrides.kpi.thresholds[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsoverrideskpi)</sup></sup>



AlertDefCaseKpiThreshold is the AlertDefCaseKpiThreshold object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          Case priority to which this threshold applies. ALERT_DEF_CASE_PRIORITY_UNSPECIFIED is not accepted.<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>string</td>
        <td>
          Time after which the KPI is breached. Whole number of seconds greater than zero, for example 300s is 5 minutes.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>enum</td>
        <td>
          KPI type to which this threshold applies. ALERT_DEF_CASE_KPI_TYPE_UNSPECIFIED is not accepted.<br/>
          <br/>
            <i>Enum</i>: timeToAcknowledge, timeToResolve, timeToUpdate<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          When false, this KPI timer does not run for cases of this priority. Defaults to false when omitted.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.overrides.priorityEscalation
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsoverrides)</sup></sup>



Priority escalation settings for the cases that this alert creates. When omitted, the company priority escalation settings apply. When present, the value replaces the company settings as a whole for these cases. enabled set to false turns off escalation for these cases.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Enable or disable priority escalation for these cases. When false, no rule is applied.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspeccasesettingsoverridespriorityescalationrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          Escalation rules. Each rule applies to cases at its fromPriority. At most one rule for each fromPriority. P1 cannot be a fromPriority, so the list has at most 4 rules. An empty or omitted list means that no rule applies, also when enabled is true.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.caseSettings.overrides.priorityEscalation.rules[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspeccasesettingsoverridespriorityescalation)</sup></sup>



AlertDefCasePriorityEscalationRule is the AlertDefCasePriorityEscalationRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fromPriority</b></td>
        <td>enum</td>
        <td>
          Priority that the case must have for this rule to apply. ALERT_DEF_CASE_PRIORITY_P1 is not accepted, because no priority is more severe. ALERT_DEF_CASE_PRIORITY_UNSPECIFIED is not accepted.<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>period</b></td>
        <td>string</td>
        <td>
          Time that a case can stay unacknowledged at fromPriority before it is escalated. Whole number of seconds greater than zero, for example 36000s is 10 hours.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>toPriority</b></td>
        <td>enum</td>
        <td>
          Priority to which the case is raised. Must be more severe than fromPriority, for example ALERT_DEF_CASE_PRIORITY_P2 when fromPriority is ALERT_DEF_CASE_PRIORITY_P3. ALERT_DEF_CASE_PRIORITY_UNSPECIFIED is not accepted.<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.dataSources[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspec)</sup></sup>



AlertDefDataSource is the AlertDefDataSource object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dataSet</b></td>
        <td>string</td>
        <td>
          File name of the dataset<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>dataSpace</b></td>
        <td>string</td>
        <td>
          Folder name of the datasource<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.incidentsSettings
<sup><sup>[↩ Parent](#alertsetspecalertsindexspec)</sup></sup>



Incident creation and management settings

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition to notify about the alert<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecincidentssettingsretriggeringperiod">retriggeringPeriod</a></b></td>
        <td>object</td>
        <td>
          AlertDefIncidentSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.incidentsSettings.retriggeringPeriod
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecincidentssettings)</sup></sup>



AlertDefIncidentSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before the alert can be retriggered<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup
<sup><sup>[↩ Parent](#alertsetspecalertsindexspec)</sup></sup>



Primary notification group for alert events

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindex">destinations</a></b></td>
        <td>[]object</td>
        <td>
          The destinations for notifications.  (Notification Center feature)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupByKeys</b></td>
        <td>[]string</td>
        <td>
          The keys to group the alerts by<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgrouprouter">router</a></b></td>
        <td>object</td>
        <td>
          The router for notifications.  (Notification Center feature)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupwebhooksindex">webhooks</a></b></td>
        <td>[]object</td>
        <td>
          The settings for webhooks associated with the alert definition<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroup)</sup></sup>



AlertNotificationDestination is the NotificationDestination object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexconnector">connector</a></b></td>
        <td>object</td>
        <td>
          The connector ID used to send notifications
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the notification should be sent<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindextriggeredroutingoverrides">triggeredRoutingOverrides</a></b></td>
        <td>object</td>
        <td>
          The routing configuration to override from the connector/preset for triggered notifications.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexpreset">preset</a></b></td>
        <td>object</td>
        <td>
          Optional preset ID for the notification destination
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexresolvedroutingoverrides">resolvedRoutingOverrides</a></b></td>
        <td>object</td>
        <td>
          Optional routing configuration to override from the connector/preset for resolved notifications.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>retriggeringPeriodMinutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before a new notification is sent for this destination<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].connector
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindex)</sup></sup>



The connector ID used to send notifications
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].connector.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindexconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].connector.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindexconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].triggeredRoutingOverrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindex)</sup></sup>



The routing configuration to override from the connector/preset for triggered notifications.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverrides">configOverrides</a></b></td>
        <td>object</td>
        <td>
          Configuration for routing notifications<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].triggeredRoutingOverrides.configOverrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindextriggeredroutingoverrides)</sup></sup>



Configuration for routing notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          the payload type for the notification<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverridesconnectorconfigfieldsindex">connectorConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Connector configuration fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverridesmessageconfigfieldsindex">messageConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Notification message configuration fields<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].triggeredRoutingOverrides.configOverrides.connectorConfigFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverrides)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].triggeredRoutingOverrides.configOverrides.messageConfigFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverrides)</sup></sup>



AlertV3MessageConfigField is the v3.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].preset
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindex)</sup></sup>



Optional preset ID for the notification destination
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].preset.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindexpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].preset.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindexpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].resolvedRoutingOverrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindex)</sup></sup>



Optional routing configuration to override from the connector/preset for resolved notifications.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverrides">configOverrides</a></b></td>
        <td>object</td>
        <td>
          Configuration for routing notifications<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].resolvedRoutingOverrides.configOverrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindexresolvedroutingoverrides)</sup></sup>



Configuration for routing notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          the payload type for the notification<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverridesconnectorconfigfieldsindex">connectorConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Connector configuration fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverridesmessageconfigfieldsindex">messageConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Notification message configuration fields<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].resolvedRoutingOverrides.configOverrides.connectorConfigFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverrides)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.destinations[index].resolvedRoutingOverrides.configOverrides.messageConfigFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverrides)</sup></sup>



AlertV3MessageConfigField is the v3.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.router
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroup)</sup></sup>



The router for notifications.  (Notification Center feature)

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the notification should be sent<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>mode</b></td>
        <td>enum</td>
        <td>
          How the router is chosen. The beforeCreate and beforeUpdate hooks turn it into the router id of the request: default is router_default, and routingLabels leaves the id empty.<br/>
          <br/>
            <i>Enum</i>: default, routingLabels<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.webhooks[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroup)</sup></sup>



AlertDefWebhooksSettings is the AlertDefWebhooksSettings object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupwebhooksindexintegration">integration</a></b></td>
        <td>object</td>
        <td>
          The integration type for webhook notifications<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.integrationRef) ? 1 : 0) + (has(self.recipients) ? 1 : 0) == 1: Exactly one of integrationRef, recipients must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the alert should be notified<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupwebhooksindexretriggeringperiod">retriggeringPeriod</a></b></td>
        <td>object</td>
        <td>
          AlertDefWebhooksSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.webhooks[index].integration
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupwebhooksindex)</sup></sup>



The integration type for webhook notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupwebhooksindexintegrationintegrationref">integrationRef</a></b></td>
        <td>object</td>
        <td>
          The integration ID for the notification
It refers to a OutboundWebhook by backend id, backend name, or custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>recipients</b></td>
        <td>[]string</td>
        <td>
          The recipients for the notification.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.webhooks[index].integration.integrationRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupwebhooksindexintegration)</sup></sup>



The integration ID for the notification
It refers to a OutboundWebhook by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupwebhooksindexintegrationintegrationrefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) != has(self.name): One of id or name is required</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupwebhooksindexintegrationintegrationrefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.webhooks[index].integration.integrationRef.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupwebhooksindexintegrationintegrationref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.webhooks[index].integration.integrationRef.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupwebhooksindexintegrationintegrationref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroup.webhooks[index].retriggeringPeriod
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupwebhooksindex)</sup></sup>



AlertDefWebhooksSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before the alert can be retriggered<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspec)</sup></sup>



AlertDefNotificationGroup is the AlertDefNotificationGroup object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindex">destinations</a></b></td>
        <td>[]object</td>
        <td>
          The destinations for notifications.  (Notification Center feature)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupByKeys</b></td>
        <td>[]string</td>
        <td>
          The keys to group the alerts by<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexrouter">router</a></b></td>
        <td>object</td>
        <td>
          The router for notifications.  (Notification Center feature)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindex">webhooks</a></b></td>
        <td>[]object</td>
        <td>
          The settings for webhooks associated with the alert definition<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindex)</sup></sup>



AlertNotificationDestination is the NotificationDestination object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexconnector">connector</a></b></td>
        <td>object</td>
        <td>
          The connector ID used to send notifications
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the notification should be sent<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverrides">triggeredRoutingOverrides</a></b></td>
        <td>object</td>
        <td>
          The routing configuration to override from the connector/preset for triggered notifications.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexpreset">preset</a></b></td>
        <td>object</td>
        <td>
          Optional preset ID for the notification destination
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverrides">resolvedRoutingOverrides</a></b></td>
        <td>object</td>
        <td>
          Optional routing configuration to override from the connector/preset for resolved notifications.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>retriggeringPeriodMinutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before a new notification is sent for this destination<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].connector
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindex)</sup></sup>



The connector ID used to send notifications
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].connector.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].connector.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].triggeredRoutingOverrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindex)</sup></sup>



The routing configuration to override from the connector/preset for triggered notifications.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverrides">configOverrides</a></b></td>
        <td>object</td>
        <td>
          Configuration for routing notifications<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].triggeredRoutingOverrides.configOverrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverrides)</sup></sup>



Configuration for routing notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          the payload type for the notification<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverridesconnectorconfigfieldsindex">connectorConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Connector configuration fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverridesmessageconfigfieldsindex">messageConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Notification message configuration fields<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].triggeredRoutingOverrides.configOverrides.connectorConfigFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverrides)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].triggeredRoutingOverrides.configOverrides.messageConfigFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverrides)</sup></sup>



AlertV3MessageConfigField is the v3.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].preset
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindex)</sup></sup>



Optional preset ID for the notification destination
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].preset.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].preset.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].resolvedRoutingOverrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindex)</sup></sup>



Optional routing configuration to override from the connector/preset for resolved notifications.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverrides">configOverrides</a></b></td>
        <td>object</td>
        <td>
          Configuration for routing notifications<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].resolvedRoutingOverrides.configOverrides
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverrides)</sup></sup>



Configuration for routing notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          the payload type for the notification<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverridesconnectorconfigfieldsindex">connectorConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Connector configuration fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverridesmessageconfigfieldsindex">messageConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Notification message configuration fields<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].resolvedRoutingOverrides.configOverrides.connectorConfigFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverrides)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].destinations[index].resolvedRoutingOverrides.configOverrides.messageConfigFields[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverrides)</sup></sup>



AlertV3MessageConfigField is the v3.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].router
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindex)</sup></sup>



The router for notifications.  (Notification Center feature)

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the notification should be sent<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>mode</b></td>
        <td>enum</td>
        <td>
          How the router is chosen. The beforeCreate and beforeUpdate hooks turn it into the router id of the request: default is router_default, and routingLabels leaves the id empty.<br/>
          <br/>
            <i>Enum</i>: default, routingLabels<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].webhooks[index]
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindex)</sup></sup>



AlertDefWebhooksSettings is the AlertDefWebhooksSettings object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindexintegration">integration</a></b></td>
        <td>object</td>
        <td>
          The integration type for webhook notifications<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.integrationRef) ? 1 : 0) + (has(self.recipients) ? 1 : 0) == 1: Exactly one of integrationRef, recipients must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the alert should be notified<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindexretriggeringperiod">retriggeringPeriod</a></b></td>
        <td>object</td>
        <td>
          AlertDefWebhooksSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].webhooks[index].integration
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindex)</sup></sup>



The integration type for webhook notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindexintegrationintegrationref">integrationRef</a></b></td>
        <td>object</td>
        <td>
          The integration ID for the notification
It refers to a OutboundWebhook by backend id, backend name, or custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>recipients</b></td>
        <td>[]string</td>
        <td>
          The recipients for the notification.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].webhooks[index].integration.integrationRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindexintegration)</sup></sup>



The integration ID for the notification
It refers to a OutboundWebhook by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindexintegrationintegrationrefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) != has(self.name): One of id or name is required</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindexintegrationintegrationrefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].webhooks[index].integration.integrationRef.backendRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindexintegrationintegrationref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].webhooks[index].integration.integrationRef.resourceRef
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindexintegrationintegrationref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.notificationGroupExcess[index].webhooks[index].retriggeringPeriod
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecnotificationgroupexcessindexwebhooksindex)</sup></sup>



AlertDefWebhooksSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before the alert can be retriggered<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.schedule
<sup><sup>[↩ Parent](#alertsetspecalertsindexspec)</sup></sup>



Alert activity schedule. Will be activated all the time if not specified.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>timeZone</b></td>
        <td>string</td>
        <td>
          Time zone, as a UTC offset. It is ignored when activeOn.timeZone is set.<br/>
          <br/>
            <i>Default</i>: UTC+00<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertsetspecalertsindexspecscheduleactiveon">activeOn</a></b></td>
        <td>object</td>
        <td>
          Schedule to have the alert active.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.spec.alerts[index].spec.schedule.activeOn
<sup><sup>[↩ Parent](#alertsetspecalertsindexspecschedule)</sup></sup>



Schedule to have the alert active.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dayOfWeek</b></td>
        <td>[]enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: sunday, monday, tuesday, wednesday, thursday, friday, saturday<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>endTime</b></td>
        <td>string</td>
        <td>
          Time of day.<br/>
          <br/>
            <i>Default</i>: 23:59<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>startTime</b></td>
        <td>string</td>
        <td>
          Time of day.<br/>
          <br/>
            <i>Default</i>: 00:00<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>timeZone</b></td>
        <td>string</td>
        <td>
          Time zone of the schedule, as an IANA Time Zone Database name such as `Europe/Berlin`. The days of the week, start time and end time are wall-clock time in this zone, and daylight saving time is applied automatically. The name must be spelled as in the IANA database; fixed UTC offsets such as `+02:00` or `UTC+2` are rejected. When it is set, schedule.timeZone is ignored.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.status
<sup><sup>[↩ Parent](#alertset)</sup></sup>



AlertSetStatus defines the observed state of an AlertSet.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertsetstatusalertsindex">alerts</a></b></td>
        <td>[]object</td>
        <td>
          Alerts contains the observed state of each managed alert.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertsetstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.status.alerts[index]
<sup><sup>[↩ Parent](#alertsetstatus)</sup></sup>



AlertSetItemStatus defines the observed state of one alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Key is the stable identity of the alert in this AlertSet.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>accessPolicyManaged</b></td>
        <td>boolean</td>
        <td>
          Deprecated: no longer set or read. Operator 2.17.0 set it while an access policy was applied, to avoid
recreating the alert on a not-found response. The API answers a policy denial with 403, not 404, so the
operator now recreates a deleted alert regardless. A value written by 2.17.0 may remain and has no effect.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID is the remote Coralogix alert ID.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          Message describes the latest synchronization failure.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          State is the latest synchronization state.<br/>
          <br/>
            <i>Enum</i>: Pending, Synced, Failed, Deleting<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### AlertSet.status.conditions[index]
<sup><sup>[↩ Parent](#alertsetstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## ApiKey
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






ApiKey is the Schema for the apikeys API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ApiKey</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#apikeyspec">spec</a></b></td>
        <td>object</td>
        <td>
          ApiKeySpec defines the desired state of a ApiKey.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.presets) || has(self.permissions): At least one of presets or permissions must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#apikeystatus">status</a></b></td>
        <td>object</td>
        <td>
          ApiKeyStatus defines the observed state of a ApiKey.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ApiKey.spec
<sup><sup>[↩ Parent](#apikey)</sup></sup>



ApiKeySpec defines the desired state of a ApiKey.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name. Not unique: another key can have the same name. Never empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#apikeyspecowner">owner</a></b></td>
        <td>object</td>
        <td>
          ApiKeyOwner is the Owner object of the API.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: spec.owner is immutable</li><li>(has(self.teamId) ? 1 : 0) + (has(self.userId) ? 1 : 0) == 1: Exactly one of teamId, userId must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>accessPolicy</b></td>
        <td>string</td>
        <td>
          JSON string representing the access policy for this API key. Defines granular permissions for users and groups. The service stores the policy as compact JSON in no stable key order, and adds the permissions of the owner type that the policy does not set, as deny, so the key can read back with more permissions than were sent. Absent when the key has no policy.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>active</b></td>
        <td>boolean</td>
        <td>
          Whether this resource is active.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>permissions</b></td>
        <td>[]string</td>
        <td>
          Permissions that the key has besides its presets. Empty when the key has none. A permission that a preset also holds is listed here when the request named it.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>presets</b></td>
        <td>[]string</td>
        <td>
          Names of the permission presets of the key. A name matches in any case.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ApiKey.spec.owner
<sup><sup>[↩ Parent](#apikeyspec)</sup></sup>



ApiKeyOwner is the Owner object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>teamId</b></td>
        <td>integer</td>
        <td>
          The team id.<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>userId</b></td>
        <td>string</td>
        <td>
          User identifier of the API key owner.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ApiKey.status
<sup><sup>[↩ Parent](#apikey)</sup></sup>



ApiKeyStatus defines the observed state of a ApiKey.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#apikeystatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ApiKey.status.conditions[index]
<sup><sup>[↩ Parent](#apikeystatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## ArchiveLogsTarget
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






ArchiveLogsTarget is the Schema for the archivelogstargets API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ArchiveLogsTarget</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#archivelogstargetspec">spec</a></b></td>
        <td>object</td>
        <td>
          ArchiveLogsTargetSpec defines the desired state of a ArchiveLogsTarget.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.s3Target) != has(self.ibmCosTarget): Exactly one of s3Target or ibmCosTarget must be specified</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#archivelogstargetstatus">status</a></b></td>
        <td>object</td>
        <td>
          ArchiveLogsTargetStatus defines the observed state of a ArchiveLogsTarget.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveLogsTarget.spec
<sup><sup>[↩ Parent](#archivelogstarget)</sup></sup>



ArchiveLogsTargetSpec defines the desired state of a ArchiveLogsTarget.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>format</b></td>
        <td>enum</td>
        <td>
          Target format.<br/>
          <br/>
            <i>Enum</i>: cxDataV1<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#archivelogstargetspecibmcostarget">ibmCosTarget</a></b></td>
        <td>object</td>
        <td>
          IbmCosTarget is an IBM Cloud Object Storage target.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>isActive</b></td>
        <td>boolean</td>
        <td>
          Whether archiving to this target is active.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#archivelogstargetspecs3target">s3Target</a></b></td>
        <td>object</td>
        <td>
          This data structure represents an S3 target.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveLogsTarget.spec.ibmCosTarget
<sup><sup>[↩ Parent](#archivelogstargetspec)</sup></sup>



IbmCosTarget is an IBM Cloud Object Storage target.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>bucketCrn</b></td>
        <td>string</td>
        <td>
          BucketCrn is the CRN of the IBM COS bucket.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>bucketType</b></td>
        <td>enum</td>
        <td>
          BucketType defines the type of the bucket.<br/>
          <br/>
            <i>Enum</i>: UNSPECIFIED, EXTERNAL, INTERNAL<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>endpoint</b></td>
        <td>string</td>
        <td>
          Endpoint is the endpoint URL for the IBM COS service.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>serviceCrn</b></td>
        <td>string</td>
        <td>
          ServiceCrn is the CRN of the service instance.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveLogsTarget.spec.s3Target
<sup><sup>[↩ Parent](#archivelogstargetspec)</sup></sup>



This data structure represents an S3 target.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>bucketName</b></td>
        <td>string</td>
        <td>
          Bucket name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>externalId</b></td>
        <td>string</td>
        <td>
          External identifier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>region</b></td>
        <td>string</td>
        <td>
          Region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>roleArn</b></td>
        <td>string</td>
        <td>
          The role arn.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveLogsTarget.status
<sup><sup>[↩ Parent](#archivelogstarget)</sup></sup>



ArchiveLogsTargetStatus defines the observed state of a ArchiveLogsTarget.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#archivelogstargetstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>retentionsActivated</b></td>
        <td>boolean</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveLogsTarget.status.conditions[index]
<sup><sup>[↩ Parent](#archivelogstargetstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## ArchiveMetricsTarget
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






ArchiveMetricsTarget is the Schema for the archivemetricstargets API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ArchiveMetricsTarget</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#archivemetricstargetspec">spec</a></b></td>
        <td>object</td>
        <td>
          ArchiveMetricsTargetSpec defines the desired state of a ArchiveMetricsTarget.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#archivemetricstargetstatus">status</a></b></td>
        <td>object</td>
        <td>
          ArchiveMetricsTargetStatus defines the observed state of a ArchiveMetricsTarget.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveMetricsTarget.spec
<sup><sup>[↩ Parent](#archivemetricstarget)</sup></sup>



ArchiveMetricsTargetSpec defines the desired state of a ArchiveMetricsTarget.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#archivemetricstargetspecresolutionpolicy">resolutionPolicy</a></b></td>
        <td>object</td>
        <td>
          This data structure is used to set the retention policy for a tenant.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>retentionDays</b></td>
        <td>integer</td>
        <td>
          The retention days for the metrics.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#archivemetricstargetspecs3target">s3Target</a></b></td>
        <td>object</td>
        <td>
          AWS S3 storage configuration.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveMetricsTarget.spec.resolutionPolicy
<sup><sup>[↩ Parent](#archivemetricstargetspec)</sup></sup>



This data structure is used to set the retention policy for a tenant.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fiveMinutesResolution</b></td>
        <td>integer</td>
        <td>
          The five minutes resolution.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>oneHourResolution</b></td>
        <td>integer</td>
        <td>
          The one hour resolution.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>rawResolution</b></td>
        <td>integer</td>
        <td>
          The raw resolution.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveMetricsTarget.spec.s3Target
<sup><sup>[↩ Parent](#archivemetricstargetspec)</sup></sup>



AWS S3 storage configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>bucketName</b></td>
        <td>string</td>
        <td>
          Bucket name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>region</b></td>
        <td>string</td>
        <td>
          Region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveMetricsTarget.status
<sup><sup>[↩ Parent](#archivemetricstarget)</sup></sup>



ArchiveMetricsTargetStatus defines the observed state of a ArchiveMetricsTarget.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#archivemetricstargetstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveMetricsTarget.status.conditions[index]
<sup><sup>[↩ Parent](#archivemetricstargetstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## ArchiveRetentions
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






ArchiveRetentions is the Schema for the archiveretentions API.
NOTE: The ArchiveRetentions is the whole list of the API, and the API owns its items. A write updates the
items by position: the n-th item of the spec updates the n-th item of the API. It cannot add,
remove, or reorder an item, and an item that the spec leaves out keeps its last value. The
position is the position in the list that the API returns, so this assumes that the API returns
the items in a stable order. Deleting the ArchiveRetentions leaves the items as they are.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ArchiveRetentions</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#archiveretentionsspec">spec</a></b></td>
        <td>object</td>
        <td>
          ArchiveRetentionsSpec defines the desired state of a ArchiveRetentions.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#archiveretentionsstatus">status</a></b></td>
        <td>object</td>
        <td>
          ArchiveRetentionsStatus defines the observed state of a ArchiveRetentions.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveRetentions.spec
<sup><sup>[↩ Parent](#archiveretentions)</sup></sup>



ArchiveRetentionsSpec defines the desired state of a ArchiveRetentions.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#archiveretentionsspecretentionsindex">retentions</a></b></td>
        <td>[]object</td>
        <td>
          The retentions of the team, ordered by `order`. The team has a fixed number of retentions, and a read creates the missing ones with default names.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### ArchiveRetentions.spec.retentions[index]
<sup><sup>[↩ Parent](#archiveretentionsspec)</sup></sup>



ArchiveRetentionsArchiveV1Retention is the archive.v1.Retention object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name. The first retention is named `Default`.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### ArchiveRetentions.status
<sup><sup>[↩ Parent](#archiveretentions)</sup></sup>



ArchiveRetentionsStatus defines the observed state of a ArchiveRetentions.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#archiveretentionsstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ArchiveRetentions.status.conditions[index]
<sup><sup>[↩ Parent](#archiveretentionsstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## ConfigurationGroup
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






ConfigurationGroup is the Schema for the configurationgroups API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ConfigurationGroup</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#configurationgroupspec">spec</a></b></td>
        <td>object</td>
        <td>
          ConfigurationGroupSpec defines the desired state of a ConfigurationGroup.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#configurationgroupstatus">status</a></b></td>
        <td>object</td>
        <td>
          ConfigurationGroupStatus defines the observed state of a ConfigurationGroup.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ConfigurationGroup.spec
<sup><sup>[↩ Parent](#configurationgroup)</sup></sup>



ConfigurationGroupSpec defines the desired state of a ConfigurationGroup.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#configurationgroupspecfamily">family</a></b></td>
        <td>object</td>
        <td>
          Latest configuration family of the group.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.preset) != has(self.raw): Exactly one of preset or raw is required</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name shown in Fleet Management, unique among the team's configuration groups.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description of the group's purpose.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>priorityOrder</b></td>
        <td>integer</td>
        <td>
          Selection priority when multiple configurations match an agent. Higher values take precedence.<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: -2.147483648e+09<br/>
            <i>Maximum</i>: 2.147483647e+09<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>tags</b></td>
        <td>[]string</td>
        <td>
          Tags for organizing the group. Tags do not select agents.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ConfigurationGroup.spec.family
<sup><sup>[↩ Parent](#configurationgroupspec)</sup></sup>



Latest configuration family of the group.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>active</b></td>
        <td>boolean</td>
        <td>
          Whether this family is eligible for delivery to matching agents. This is not confirmation that an agent has applied it.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#configurationgroupspecfamilypreset">preset</a></b></td>
        <td>object</td>
        <td>
          Configuration template settings; present when the family has a chartName and observability features.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#configurationgroupspecfamilyraw">raw</a></b></td>
        <td>object</td>
        <td>
          Inputs of a configuration family defined directly by its remote configurations; present when the family has no chartName.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ConfigurationGroup.spec.family.preset
<sup><sup>[↩ Parent](#configurationgroupspecfamily)</sup></sup>



Configuration template settings; present when the family has a chartName and observability features.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>chartName</b></td>
        <td>enum</td>
        <td>
          Configuration template type: CHART_NAME_OTEL_INTEGRATION for Kubernetes, CHART_NAME_OTEL_ECS_EC2 for ECS on EC2, or CHART_NAME_OTEL_LINUX_STANDALONE, CHART_NAME_OTEL_WINDOWS_STANDALONE, or CHART_NAME_OTEL_MACOS_STANDALONE for hosts.<br/>
          <br/>
            <i>Enum</i>: CHART_NAME_OTEL_INTEGRATION, CHART_NAME_OTEL_LINUX_STANDALONE, CHART_NAME_OTEL_WINDOWS_STANDALONE, CHART_NAME_OTEL_MACOS_STANDALONE, CHART_NAME_OTEL_ECS_EC2<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>chartVersion</b></td>
        <td>string</td>
        <td>
          Configuration template version. It determines the OTel Collector version, the generated collector configuration, and which integrationVersion values are supported. Unsupported versions are rejected.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observabilityFeatures</b></td>
        <td>string</td>
        <td>
          Observability feature settings for the configuration template, as a JSON object string; the available features depend on chartName and integrationVersion. Example: `{"logs":{"enabled":true}}`.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>integrationVersion</b></td>
        <td>string</td>
        <td>
          Version of the observability features format used for this configuration family.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>metadata</b></td>
        <td>map[string]string</td>
        <td>
          Environment setup values for the configuration template, such as ClusterName, KubernetesRunningOn, ApplicationName, or SubsystemName. Example: `{"ClusterName":"production-eu2"}`.<br/>
          <br/>
            <i>Validations</i>:<li>self.all(k, size(self[k]) <= 4096): metadata values must be at most 4096 characters</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ConfigurationGroup.spec.family.raw
<sup><sup>[↩ Parent](#configurationgroupspecfamily)</sup></sup>



Inputs of a configuration family defined directly by its remote configurations; present when the family has no chartName.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#configurationgroupspecfamilyrawremoteconfigurationsindex">remoteConfigurations</a></b></td>
        <td>[]object</td>
        <td>
          Remote configurations of this configuration family.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>collectorVersion</b></td>
        <td>string</td>
        <td>
          Collector semantic version targeted by this family. This is separate from the family version and the Supervisor image tag.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>metadata</b></td>
        <td>map[string]string</td>
        <td>
          Metadata stored with this configuration family. Example: `{"team":"platform"}`.<br/>
          <br/>
            <i>Validations</i>:<li>self.all(k, size(self[k]) <= 4096): metadata values must be at most 4096 characters</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ConfigurationGroup.spec.family.raw.remoteConfigurations[index]
<sup><sup>[↩ Parent](#configurationgroupspecfamilyraw)</sup></sup>



ConfigurationGroupRemoteConfiguration is the RemoteConfiguration object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>rawConfiguration</b></td>
        <td>string</td>
        <td>
          Collector YAML sent to matching agents.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#configurationgroupspecfamilyrawremoteconfigurationsindexagentselector">agentSelector</a></b></td>
        <td>object</td>
        <td>
          Flat agent attributes that match agents for this configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Remote configuration name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ConfigurationGroup.spec.family.raw.remoteConfigurations[index].agentSelector
<sup><sup>[↩ Parent](#configurationgroupspecfamilyrawremoteconfigurationsindex)</sup></sup>



Flat agent attributes that match agents for this configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>attributes</b></td>
        <td>map[string]string</td>
        <td>
          Attributes of the stored selector. A remote configuration saved with an omitted or empty selector is returned without agentSelector, so the empty match-all selection is preserved; attributes are not expanded to the currently matched agents. Example: `{"cx.agent.type":"docker","host.name":"collector-host-01","service.version":"0.160.0"}`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ConfigurationGroup.status
<sup><sup>[↩ Parent](#configurationgroup)</sup></sup>



ConfigurationGroupStatus defines the observed state of a ConfigurationGroup.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#configurationgroupstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ConfigurationGroup.status.conditions[index]
<sup><sup>[↩ Parent](#configurationgroupstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Connector
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Connector is the Schema for the connectors API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Connector</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#connectorspec">spec</a></b></td>
        <td>object</td>
        <td>
          ConnectorSpec defines the desired state of a Connector.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#connectorstatus">status</a></b></td>
        <td>object</td>
        <td>
          ConnectorStatus defines the observed state of a Connector.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Connector.spec
<sup><sup>[↩ Parent](#connector)</sup></sup>



ConnectorSpec defines the desired state of a Connector.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#connectorspecconnectorconfig">connectorConfig</a></b></td>
        <td>object</td>
        <td>
          ConnectorConfig is the configuration of the connector.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description is the description of the connector.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name is the name of the connector.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>enum</td>
        <td>
          Type is the type of the connector. Can be one of slack, genericHttps, pagerDuty, pagerDutyIncidents, email, serviceNow, microsoftTeams, eventBridge, or incidentIo (preview).<br/>
          <br/>
            <i>Enum</i>: slack, genericHttps, pagerDuty, pagerDutyIncidents, email, serviceNow, microsoftTeams, eventBridge, incidentIo, zendesk<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#connectorspecconfigoverridesindex">configOverrides</a></b></td>
        <td>[]object</td>
        <td>
          ConfigOverrides are the entity type config overrides for the connector.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Connector.spec.connectorConfig
<sup><sup>[↩ Parent](#connectorspec)</sup></sup>



ConnectorConfig is the configuration of the connector.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#connectorspecconnectorconfigfieldsindex">fields</a></b></td>
        <td>[]object</td>
        <td>
          Fields are the fields of the connector config.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Connector.spec.connectorConfig.fields[index]
<sup><sup>[↩ Parent](#connectorspecconnectorconfig)</sup></sup>



ConnectorNotificationCenterConnectorConfigField is the notification_center.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          FieldName is the name of the field. e.g. "channel" for slack.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#connectorspecconnectorconfigfieldsindexsecretkeyref">secretKeyRef</a></b></td>
        <td>object</td>
        <td>
          SecretKeyRef is a reference to a Secret key that holds the value of value.
The operator reads the Secret in the namespace of the resource. Conflicts with Value.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Value is the literal value of the field. Conflicts with SecretKeyRef.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Connector.spec.connectorConfig.fields[index].secretKeyRef
<sup><sup>[↩ Parent](#connectorspecconnectorconfigfieldsindex)</sup></sup>



SecretKeyRef is a reference to a Secret key that holds the value of value.
The operator reads the Secret in the namespace of the resource. Conflicts with Value.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Connector.spec.configOverrides[index]
<sup><sup>[↩ Parent](#connectorspec)</sup></sup>



ConnectorEntityTypeConfigOverrides is the EntityTypeConfigOverrides object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>entityType</b></td>
        <td>enum</td>
        <td>
          EntityType is the entity type for the config override. Can be one of alerts or cases.<br/>
          <br/>
            <i>Enum</i>: alerts, cases<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#connectorspecconfigoverridesindexfieldsindex">fields</a></b></td>
        <td>[]object</td>
        <td>
          Fields are the templated fields for the config override.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Connector.spec.configOverrides[index].fields[index]
<sup><sup>[↩ Parent](#connectorspecconfigoverridesindex)</sup></sup>



ConnectorTemplatedConnectorConfigField is the TemplatedConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          FieldName is the name of the field. e.g. "channel" for slack.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          Template is the literal template for the field. Conflicts with TemplateSecretKeyRef. Use TemplateSecretKeyRef when the template holds a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#connectorspecconfigoverridesindexfieldsindextemplatesecretkeyref">templateSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          TemplateSecretKeyRef is a reference to a Secret key that holds the value of template.
The operator reads the Secret in the namespace of the resource. Conflicts with Template.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Connector.spec.configOverrides[index].fields[index].templateSecretKeyRef
<sup><sup>[↩ Parent](#connectorspecconfigoverridesindexfieldsindex)</sup></sup>



TemplateSecretKeyRef is a reference to a Secret key that holds the value of template.
The operator reads the Secret in the namespace of the resource. Conflicts with Template.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Connector.status
<sup><sup>[↩ Parent](#connector)</sup></sup>



ConnectorStatus defines the observed state of a Connector.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#connectorstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Connector.status.conditions[index]
<sup><sup>[↩ Parent](#connectorstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## CustomEnrichment
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






CustomEnrichment is the Schema for the customenrichments API.
See also https://coralogix.com/docs/user-guides/data-transformation/enrichments/custom-enrichment/#configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>CustomEnrichment</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#customenrichmentspec">spec</a></b></td>
        <td>object</td>
        <td>
          CustomEnrichmentSpec defines the desired state of CustomEnrichment.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.csv) != has(self.configMapRef): Exactly one of csv or configMapRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#customenrichmentstatus">status</a></b></td>
        <td>object</td>
        <td>
          CustomEnrichmentStatus defines the observed state of CustomEnrichment.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### CustomEnrichment.spec
<sup><sup>[↩ Parent](#customenrichment)</sup></sup>



CustomEnrichmentSpec defines the desired state of CustomEnrichment.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          The description of the custom enrichment.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          The name of the custom enrichment.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#customenrichmentspecconfigmapref">configMapRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a ConfigMap that contains the CSV data. Conflicts with CSV.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>csv</b></td>
        <td>string</td>
        <td>
          Inline CSV data. Conflicts with ConfigMapRef.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### CustomEnrichment.spec.configMapRef
<sup><sup>[↩ Parent](#customenrichmentspec)</sup></sup>



Reference to a ConfigMap that contains the CSV data. Conflicts with CSV.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the ConfigMap or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### CustomEnrichment.status
<sup><sup>[↩ Parent](#customenrichment)</sup></sup>



CustomEnrichmentStatus defines the observed state of CustomEnrichment.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#customenrichmentstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### CustomEnrichment.status.conditions[index]
<sup><sup>[↩ Parent](#customenrichmentstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## CustomRole
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






CustomRole is the Schema for the customroles API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>CustomRole</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#customrolespec">spec</a></b></td>
        <td>object</td>
        <td>
          CustomRoleSpec defines the desired state of a CustomRole.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#customrolestatus">status</a></b></td>
        <td>object</td>
        <td>
          CustomRoleStatus defines the observed state of a CustomRole.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### CustomRole.spec
<sup><sup>[↩ Parent](#customrole)</sup></sup>



CustomRoleSpec defines the desired state of a CustomRole.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name. Unique in the team: the create and update operations answer 409 for a name that another role of the team has.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>parentRoleName</b></td>
        <td>string</td>
        <td>
          The parent role name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>permissions</b></td>
        <td>[]string</td>
        <td>
          List of permissions. The get operation returns the permissions that the role owns, in the case that they were written in. The list operation returns them together with the permissions of the parent role.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### CustomRole.status
<sup><sup>[↩ Parent](#customrole)</sup></sup>



CustomRoleStatus defines the observed state of a CustomRole.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#customrolestatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### CustomRole.status.conditions[index]
<sup><sup>[↩ Parent](#customrolestatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Dashboard
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Dashboard is the Schema for the dashboards API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Dashboard</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#dashboardspec">spec</a></b></td>
        <td>object</td>
        <td>
          DashboardSpec defines the desired state of a Dashboard.<br/>
          <br/>
            <i>Validations</i>:<li>!(has(self.json) && has(self.configMapRef)): Only one of json or configMapRef can be declared at the same time</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#dashboardstatus">status</a></b></td>
        <td>object</td>
        <td>
          DashboardStatus defines the observed state of a Dashboard.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Dashboard.spec
<sup><sup>[↩ Parent](#dashboard)</sup></sup>



DashboardSpec defines the desired state of a Dashboard.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>accessPolicy</b></td>
        <td>string</td>
        <td>
          JSON string representing the access policy for this dashboard. Defines granular permissions for users and groups.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#dashboardspecconfigmapref">configMapRef</a></b></td>
        <td>object</td>
        <td>
          ConfigMapRef names the key of a ConfigMap in the namespace of the CR that holds the JSON text.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#dashboardspecfolderref">folderRef</a></b></td>
        <td>object</td>
        <td>
          DashboardFolderRef places the dashboard in a folder. It replaces the folder of the JSON content.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) || has(self.resourceRef): One of backendRef or resourceRef is required</li><li>!(has(self.backendRef) && has(self.resourceRef)): Only one of backendRef or resourceRef can be declared at the same time</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>gzipJson</b></td>
        <td>string</td>
        <td>
          GzipJson is the JSON text compressed with gzip. It is base64-encoded in YAML. It wins over configMapRef.<br/>
          <br/>
            <i>Format</i>: byte<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>json</b></td>
        <td>string</td>
        <td>
          Json is the Dashboard as JSON text. It wins over gzipJson and configMapRef.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Dashboard.spec.configMapRef
<sup><sup>[↩ Parent](#dashboardspec)</sup></sup>



ConfigMapRef names the key of a ConfigMap in the namespace of the CR that holds the JSON text.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key to select.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the ConfigMap or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Dashboard.spec.folderRef
<sup><sup>[↩ Parent](#dashboardspec)</sup></sup>



DashboardFolderRef places the dashboard in a folder. It replaces the folder of the JSON content.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#dashboardspecfolderrefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) || has(self.path): One of id or path is required</li><li>!(has(self.id) && has(self.path)): Only one of id or path can be declared at the same time</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#dashboardspecfolderrefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Dashboard.spec.folderRef.backendRef
<sup><sup>[↩ Parent](#dashboardspecfolderref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          Reference to a folder by its backend's ID.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>path</b></td>
        <td>string</td>
        <td>
          Reference to a folder by its path (<parent-folder-name-1>/<parent-folder-name-2>/<folder-name>).<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Dashboard.spec.folderRef.resourceRef
<sup><sup>[↩ Parent](#dashboardspecfolderref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Dashboard.status
<sup><sup>[↩ Parent](#dashboard)</sup></sup>



DashboardStatus defines the observed state of a Dashboard.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#dashboardstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>imported</b></td>
        <td>boolean</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Dashboard.status.conditions[index]
<sup><sup>[↩ Parent](#dashboardstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## DashboardsFolder
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






DashboardsFolder is the Schema for the dashboardsfolders API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>DashboardsFolder</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#dashboardsfolderspec">spec</a></b></td>
        <td>object</td>
        <td>
          DashboardsFolderSpec defines the desired state of a DashboardsFolder.<br/>
          <br/>
            <i>Validations</i>:<li>!(has(self.parentFolderId) && has(self.parentFolderRef)): Only one of parentFolderID or parentFolderRef can be declared at the same time</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#dashboardsfolderstatus">status</a></b></td>
        <td>object</td>
        <td>
          DashboardsFolderStatus defines the observed state of a DashboardsFolder.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DashboardsFolder.spec
<sup><sup>[↩ Parent](#dashboardsfolder)</sup></sup>



DashboardsFolderSpec defines the desired state of a DashboardsFolder.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name. The service rejects a folder without a name, with an empty name, or with a name longer than 100 characters. Folder names are unique in the company.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>customId</b></td>
        <td>string</td>
        <td>
          Unique identifier. A UUID.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: spec.customId is immutable</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>parentFolderId</b></td>
        <td>string</td>
        <td>
          The parent id. A UUID that must differ from this folder's own id.
It holds the backend id of a DashboardsFolder.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#dashboardsfolderspecparentfolderref">parentFolderRef</a></b></td>
        <td>object</td>
        <td>
          It refers to a DashboardsFolder custom resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DashboardsFolder.spec.parentFolderRef
<sup><sup>[↩ Parent](#dashboardsfolderspec)</sup></sup>



It refers to a DashboardsFolder custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DashboardsFolder.status
<sup><sup>[↩ Parent](#dashboardsfolder)</sup></sup>



DashboardsFolderStatus defines the observed state of a DashboardsFolder.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#dashboardsfolderstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DashboardsFolder.status.conditions[index]
<sup><sup>[↩ Parent](#dashboardsfolderstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Enrichment
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Enrichment is the Schema for the enrichments API.
Will overwrite the existing enrichments on the Coralogix side,
so it should contain all enrichments that should be applied, not just the new ones.
See also https://coralogix.com/docs/user-guides/data-transformation/enrichments/custom-enrichment/#configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Enrichment</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#enrichmentspec">spec</a></b></td>
        <td>object</td>
        <td>
          EnrichmentSpec defines the desired state of Enrichment.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#enrichmentstatus">status</a></b></td>
        <td>object</td>
        <td>
          EnrichmentStatus defines the observed state of Enrichment.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.spec
<sup><sup>[↩ Parent](#enrichment)</sup></sup>



EnrichmentSpec defines the desired state of Enrichment.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#enrichmentspecenrichmentsindex">enrichments</a></b></td>
        <td>[]object</td>
        <td>
          List of enrichments to apply. Each enrichment must have exactly one of GeoIp, SuspiciousIp, Aws, or Custom set.
Will overwrite the existing enrichments on the Coralogix side,
so it should contain all enrichments that should be applied, not just the new ones.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Enrichment.spec.enrichments[index]
<sup><sup>[↩ Parent](#enrichmentspec)</sup></sup>



EnrichmentType must have exactly one of GeoIp, SuspiciousIp, Aws, or Custom set.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#enrichmentspecenrichmentsindexaws">aws</a></b></td>
        <td>object</td>
        <td>
          Coralogix allows you to enrich your logs with the data from a chosen AWS resource.
The feature enriches every log that contains a particular resourceId,
associated with the metadata of a chosen AWS resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#enrichmentspecenrichmentsindexcustom">custom</a></b></td>
        <td>object</td>
        <td>
          Custom Log Enrichment with Coralogix enables you to easily enrich your log data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#enrichmentspecenrichmentsindexgeoip">geoIp</a></b></td>
        <td>object</td>
        <td>
          Set of fields to enrich with geo_ip information.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#enrichmentspecenrichmentsindexsuspiciousip">suspiciousIp</a></b></td>
        <td>object</td>
        <td>
          Coralogix allows you to automatically discover threats on your web servers
by enriching your logs with the most updated IP blacklists.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.spec.enrichments[index].aws
<sup><sup>[↩ Parent](#enrichmentspecenrichmentsindex)</sup></sup>



Coralogix allows you to enrich your logs with the data from a chosen AWS resource.
The feature enriches every log that contains a particular resourceId,
associated with the metadata of a chosen AWS resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>resourceType</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enrichedFieldName</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>selectedColumns</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.spec.enrichments[index].custom
<sup><sup>[↩ Parent](#enrichmentspecenrichmentsindex)</sup></sup>



Custom Log Enrichment with Coralogix enables you to easily enrich your log data.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#enrichmentspecenrichmentsindexcustomcustomenrichmentref">customEnrichmentRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enrichedFieldName</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>selectedColumns</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.spec.enrichments[index].custom.customEnrichmentRef
<sup><sup>[↩ Parent](#enrichmentspecenrichmentsindexcustom)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#enrichmentspecenrichmentsindexcustomcustomenrichmentrefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a CustomEnrichment in the backend.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#enrichmentspecenrichmentsindexcustomcustomenrichmentrefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a CustomEnrichment resource in the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.spec.enrichments[index].custom.customEnrichmentRef.backendRef
<sup><sup>[↩ Parent](#enrichmentspecenrichmentsindexcustomcustomenrichmentref)</sup></sup>



BackendRef is a reference to a CustomEnrichment in the backend.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>integer</td>
        <td>
          ID of the CustomEnrichment in the backend.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Enrichment.spec.enrichments[index].custom.customEnrichmentRef.resourceRef
<sup><sup>[↩ Parent](#enrichmentspecenrichmentsindexcustomcustomenrichmentref)</sup></sup>



ResourceRef is a reference to a CustomEnrichment resource in the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.spec.enrichments[index].geoIp
<sup><sup>[↩ Parent](#enrichmentspecenrichmentsindex)</sup></sup>



Set of fields to enrich with geo_ip information.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enrichedFieldName</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>selectedColumns</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>withAsn</b></td>
        <td>boolean</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.spec.enrichments[index].suspiciousIp
<sup><sup>[↩ Parent](#enrichmentspecenrichmentsindex)</sup></sup>



Coralogix allows you to automatically discover threats on your web servers
by enriching your logs with the most updated IP blacklists.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enrichedFieldName</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>selectedColumns</b></td>
        <td>[]string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.status
<sup><sup>[↩ Parent](#enrichment)</sup></sup>



EnrichmentStatus defines the observed state of Enrichment.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#enrichmentstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Enrichment.status.conditions[index]
<sup><sup>[↩ Parent](#enrichmentstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Events2Metric
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Events2Metric is the Schema for the events2metrics API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Events2Metric</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#events2metricspec">spec</a></b></td>
        <td>object</td>
        <td>
          Events2MetricSpec defines the desired state of a Events2Metric.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#events2metricstatus">status</a></b></td>
        <td>object</td>
        <td>
          Events2MetricStatus defines the observed state of a Events2Metric.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Events2Metric.spec
<sup><sup>[↩ Parent](#events2metric)</sup></sup>



Events2MetricSpec defines the desired state of a Events2Metric.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable name for this E2M.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#events2metricspecquery">query</a></b></td>
        <td>object</td>
        <td>
          Events2MetricSpecQuery holds the query fields of the released CR.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.spans) ? 1 : 0) + (has(self.logs) ? 1 : 0) == 1: Exactly one of spans, logs must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>dataSource</b></td>
        <td>string</td>
        <td>
          Optional data source in namespace/dataset_name format. If not set, defaults to the standard logs/spans stream.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description of this E2M.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#events2metricspecmetricfieldsindex">metricFields</a></b></td>
        <td>[]object</td>
        <td>
          Metric fields to extract and aggregate from the events.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#events2metricspecmetriclabelsindex">metricLabels</a></b></td>
        <td>[]object</td>
        <td>
          Metric labels to attach to the generated metrics.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>permutationsLimit</b></td>
        <td>integer</td>
        <td>
          This data structure represents the limit of events2metrics permutations and if the limit was exceeded<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Events2Metric.spec.query
<sup><sup>[↩ Parent](#events2metricspec)</sup></sup>



Events2MetricSpecQuery holds the query fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#events2metricspecquerylogs">logs</a></b></td>
        <td>object</td>
        <td>
          This data structure represents a query for logs.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#events2metricspecqueryspans">spans</a></b></td>
        <td>object</td>
        <td>
          This data structure represents a query for spans.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Events2Metric.spec.query.logs
<sup><sup>[↩ Parent](#events2metricspecquery)</sup></sup>



This data structure represents a query for logs.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>alias</b></td>
        <td>string</td>
        <td>
          The alias.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>applicationNameFilters</b></td>
        <td>[]string</td>
        <td>
          The applicationname filters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>lucene</b></td>
        <td>string</td>
        <td>
          The lucene.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severityFilters</b></td>
        <td>[]enum</td>
        <td>
          The severity filters.<br/>
          <br/>
            <i>Enum</i>: debug, verbose, info, warn, error, critical<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>subsystemNameFilters</b></td>
        <td>[]string</td>
        <td>
          The subsystemname filters.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Events2Metric.spec.query.spans
<sup><sup>[↩ Parent](#events2metricspecquery)</sup></sup>



This data structure represents a query for spans.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>actionFilters</b></td>
        <td>[]string</td>
        <td>
          The action filters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>applicationNameFilters</b></td>
        <td>[]string</td>
        <td>
          The applicationname filters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>lucene</b></td>
        <td>string</td>
        <td>
          The lucene.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>serviceFilters</b></td>
        <td>[]string</td>
        <td>
          The service filters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>subsystemNameFilters</b></td>
        <td>[]string</td>
        <td>
          The subsystemname filters.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Events2Metric.spec.metricFields[index]
<sup><sup>[↩ Parent](#events2metricspec)</sup></sup>



Events2MetricV2MetricField is the v2.MetricField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The source field.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>targetBaseMetricName</b></td>
        <td>string</td>
        <td>
          The target base metric name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#events2metricspecmetricfieldsindexaggregationsindex">aggregations</a></b></td>
        <td>[]object</td>
        <td>
          The aggregations.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Events2Metric.spec.metricFields[index].aggregations[index]
<sup><sup>[↩ Parent](#events2metricspecmetricfieldsindex)</sup></sup>



Events2MetricV2Aggregation is the v2.Aggregation object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#events2metricspecmetricfieldsindexaggregationsindexaggmetadata">aggMetadata</a></b></td>
        <td>object</td>
        <td>
          Events2MetricV2AggregationAggMetadata holds the aggMetadata fields of the released CR.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.samples) ? 1 : 0) + (has(self.histogram) ? 1 : 0) <= 1: At most one of samples, histogram can be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>aggType</b></td>
        <td>enum</td>
        <td>
          Agg type.<br/>
          <br/>
            <i>Enum</i>: min, max, count, avg, sum, histogram, samples<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Whether this resource is enabled.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>targetMetricName</b></td>
        <td>string</td>
        <td>
          Name of the target metric produced by this aggregation.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Events2Metric.spec.metricFields[index].aggregations[index].aggMetadata
<sup><sup>[↩ Parent](#events2metricspecmetricfieldsindexaggregationsindex)</sup></sup>



Events2MetricV2AggregationAggMetadata holds the aggMetadata fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#events2metricspecmetricfieldsindexaggregationsindexaggmetadatahistogram">histogram</a></b></td>
        <td>object</td>
        <td>
          e2m aggregate histogram type metadata<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#events2metricspecmetricfieldsindexaggregationsindexaggmetadatasamples">samples</a></b></td>
        <td>object</td>
        <td>
          This data structure represents the e2m aggregate samples<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Events2Metric.spec.metricFields[index].aggregations[index].aggMetadata.histogram
<sup><sup>[↩ Parent](#events2metricspecmetricfieldsindexaggregationsindexaggmetadata)</sup></sup>



e2m aggregate histogram type metadata

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>buckets</b></td>
        <td>[]int or string</td>
        <td>
          The buckets.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Events2Metric.spec.metricFields[index].aggregations[index].aggMetadata.samples
<sup><sup>[↩ Parent](#events2metricspecmetricfieldsindexaggregationsindexaggmetadata)</sup></sup>



This data structure represents the e2m aggregate samples

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>sampleType</b></td>
        <td>enum</td>
        <td>
          Sample type.<br/>
          <br/>
            <i>Enum</i>: min, max<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Events2Metric.spec.metricLabels[index]
<sup><sup>[↩ Parent](#events2metricspec)</sup></sup>



Events2MetricMetricLabel is the MetricLabel object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The source field.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>targetLabel</b></td>
        <td>string</td>
        <td>
          The target label.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Events2Metric.status
<sup><sup>[↩ Parent](#events2metric)</sup></sup>



Events2MetricStatus defines the observed state of a Events2Metric.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#events2metricstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Events2Metric.status.conditions[index]
<sup><sup>[↩ Parent](#events2metricstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## GlobalRouter
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






GlobalRouter is the Schema for the globalrouters API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>GlobalRouter</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#globalrouterspec">spec</a></b></td>
        <td>object</td>
        <td>
          GlobalRouterSpec defines the desired state of a GlobalRouter.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterstatus">status</a></b></td>
        <td>object</td>
        <td>
          GlobalRouterStatus defines the observed state of a GlobalRouter.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec
<sup><sup>[↩ Parent](#globalrouter)</sup></sup>



GlobalRouterSpec defines the desired state of a GlobalRouter.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>disabled</b></td>
        <td>boolean</td>
        <td>
          Whether the router is disabled.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>entityLabels</b></td>
        <td>map[string]string</td>
        <td>
          The entity labels.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbackindex">fallback</a></b></td>
        <td>[]object</td>
        <td>
          The fallback destinations to be used if no rule matches. Deprecated: use fallbackTargets. A router cannot set both fallback and fallbackTargets. The server does not keep the order of the targets.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbacktargetsindex">fallbackTargets</a></b></td>
        <td>[]object</td>
        <td>
          The fallback targets. A router cannot set both fallback and fallbackTargets. The server does not keep the order of the fallback targets.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          Unique identifier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecroutinglabels">routingLabels</a></b></td>
        <td>object</td>
        <td>
          Allows to configure routing labels which are used for routers resolution. Every router needs at least one label, except the default router, whose `id` is `router_default`. The default router must have no labels.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          List of rules.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallback[index]
<sup><sup>[↩ Parent](#globalrouterspec)</sup></sup>



GlobalRouterRoutingTarget is the RoutingTarget object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecfallbackindexconnector">connector</a></b></td>
        <td>object</td>
        <td>
          The connector id.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>customDetails</b></td>
        <td>map[string]string</td>
        <td>
          The custom details.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbackindexpreset">preset</a></b></td>
        <td>object</td>
        <td>
          The preset id.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallback[index].connector
<sup><sup>[↩ Parent](#globalrouterspecfallbackindex)</sup></sup>



The connector id.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecfallbackindexconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbackindexconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallback[index].connector.backendRef
<sup><sup>[↩ Parent](#globalrouterspecfallbackindexconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallback[index].connector.resourceRef
<sup><sup>[↩ Parent](#globalrouterspecfallbackindexconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallback[index].preset
<sup><sup>[↩ Parent](#globalrouterspecfallbackindex)</sup></sup>



The preset id.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecfallbackindexpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbackindexpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallback[index].preset.backendRef
<sup><sup>[↩ Parent](#globalrouterspecfallbackindexpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallback[index].preset.resourceRef
<sup><sup>[↩ Parent](#globalrouterspecfallbackindexpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallbackTargets[index]
<sup><sup>[↩ Parent](#globalrouterspec)</sup></sup>



GlobalRouterFallbackTarget is the FallbackTarget object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>entityType</b></td>
        <td>enum</td>
        <td>
          Entity type.<br/>
          <br/>
            <i>Enum</i>: alerts, cases<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbacktargetsindextarget">target</a></b></td>
        <td>object</td>
        <td>
          Defines routing target for notifications<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallbackTargets[index].target
<sup><sup>[↩ Parent](#globalrouterspecfallbacktargetsindex)</sup></sup>



Defines routing target for notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecfallbacktargetsindextargetconnector">connector</a></b></td>
        <td>object</td>
        <td>
          The connector id.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>customDetails</b></td>
        <td>map[string]string</td>
        <td>
          The custom details.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbacktargetsindextargetpreset">preset</a></b></td>
        <td>object</td>
        <td>
          The preset id.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallbackTargets[index].target.connector
<sup><sup>[↩ Parent](#globalrouterspecfallbacktargetsindextarget)</sup></sup>



The connector id.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecfallbacktargetsindextargetconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbacktargetsindextargetconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallbackTargets[index].target.connector.backendRef
<sup><sup>[↩ Parent](#globalrouterspecfallbacktargetsindextargetconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallbackTargets[index].target.connector.resourceRef
<sup><sup>[↩ Parent](#globalrouterspecfallbacktargetsindextargetconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallbackTargets[index].target.preset
<sup><sup>[↩ Parent](#globalrouterspecfallbacktargetsindextarget)</sup></sup>



The preset id.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecfallbacktargetsindextargetpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecfallbacktargetsindextargetpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallbackTargets[index].target.preset.backendRef
<sup><sup>[↩ Parent](#globalrouterspecfallbacktargetsindextargetpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.fallbackTargets[index].target.preset.resourceRef
<sup><sup>[↩ Parent](#globalrouterspecfallbacktargetsindextargetpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.routingLabels
<sup><sup>[↩ Parent](#globalrouterspec)</sup></sup>



Allows to configure routing labels which are used for routers resolution. Every router needs at least one label, except the default router, whose `id` is `router_default`. The default router must have no labels.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>environment</b></td>
        <td>string</td>
        <td>
          The environment. The limit is 255 bytes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>service</b></td>
        <td>string</td>
        <td>
          Service name. The limit is 255 bytes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>team</b></td>
        <td>string</td>
        <td>
          Team. The limit is 255 bytes.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.rules[index]
<sup><sup>[↩ Parent](#globalrouterspec)</sup></sup>



GlobalRouterRoutingRule is the RoutingRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>condition</b></td>
        <td>string</td>
        <td>
          Condition.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecrulesindextargetsindex">targets</a></b></td>
        <td>[]object</td>
        <td>
          List of targets. The server does not keep the order of the targets.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>customDetails</b></td>
        <td>map[string]string</td>
        <td>
          The custom details.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>entityType</b></td>
        <td>enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: alerts, cases<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.rules[index].targets[index]
<sup><sup>[↩ Parent](#globalrouterspecrulesindex)</sup></sup>



GlobalRouterRoutingTarget is the RoutingTarget object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecrulesindextargetsindexconnector">connector</a></b></td>
        <td>object</td>
        <td>
          The connector id.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>customDetails</b></td>
        <td>map[string]string</td>
        <td>
          The custom details.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecrulesindextargetsindexpreset">preset</a></b></td>
        <td>object</td>
        <td>
          The preset id.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.rules[index].targets[index].connector
<sup><sup>[↩ Parent](#globalrouterspecrulesindextargetsindex)</sup></sup>



The connector id.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecrulesindextargetsindexconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecrulesindextargetsindexconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.rules[index].targets[index].connector.backendRef
<sup><sup>[↩ Parent](#globalrouterspecrulesindextargetsindexconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.rules[index].targets[index].connector.resourceRef
<sup><sup>[↩ Parent](#globalrouterspecrulesindextargetsindexconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.rules[index].targets[index].preset
<sup><sup>[↩ Parent](#globalrouterspecrulesindextargetsindex)</sup></sup>



The preset id.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterspecrulesindextargetsindexpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#globalrouterspecrulesindextargetsindexpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.rules[index].targets[index].preset.backendRef
<sup><sup>[↩ Parent](#globalrouterspecrulesindextargetsindexpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### GlobalRouter.spec.rules[index].targets[index].preset.resourceRef
<sup><sup>[↩ Parent](#globalrouterspecrulesindextargetsindexpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.status
<sup><sup>[↩ Parent](#globalrouter)</sup></sup>



GlobalRouterStatus defines the observed state of a GlobalRouter.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#globalrouterstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### GlobalRouter.status.conditions[index]
<sup><sup>[↩ Parent](#globalrouterstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Group
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Group is the Schema for the groups API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Group</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#groupspec">spec</a></b></td>
        <td>object</td>
        <td>
          GroupSpec defines the desired state of a Group.<br/>
          <br/>
            <i>Validations</i>:<li>!has(self.membersPolicy) || self.membersPolicy != 'unmanaged' || !has(self.members) || size(self.members) == 0: spec.members must be empty when spec.membersPolicy is unmanaged</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#groupstatus">status</a></b></td>
        <td>object</td>
        <td>
          GroupStatus defines the observed state of a Group.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec
<sup><sup>[↩ Parent](#group)</sup></sup>



GroupSpec defines the desired state of a Group.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the group.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#groupspeccustomrole">customRole</a></b></td>
        <td>object</td>
        <td>
          Custom role applied to the group.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#groupspeccustomrolesindex">customRoles</a></b></td>
        <td>[]object</td>
        <td>
          Deprecated: use customRole. Kept so Groups created against Helm chart 1.0
(spec.customRoles) keep their role after CRD upgrade. The operator uses
customRole when set, otherwise the first customRoles entry.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description of the group.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupType</b></td>
        <td>enum</td>
        <td>
          Type of the group.<br/>
          <br/>
            <i>Enum</i>: unspecified, open, closed, restricted<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#groupspecmembersindex">members</a></b></td>
        <td>[]object</td>
        <td>
          Members of the group.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>membersPolicy</b></td>
        <td>enum</td>
        <td>
          Who owns the member list. managed (the default) makes spec.members the complete list, so an omitted list removes every member. unmanaged leaves the remote members alone, for a group whose members are kept in the Coralogix UI or by another tool; spec.members must then be empty.<br/>
          <br/>
            <i>Enum</i>: managed, unmanaged<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#groupspecscope">scope</a></b></td>
        <td>object</td>
        <td>
          Scope attached to the group.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec.customRole
<sup><sup>[↩ Parent](#groupspec)</sup></sup>



Custom role applied to the group.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#groupspeccustomroleresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to the custom role within the cluster.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Group.spec.customRole.resourceRef
<sup><sup>[↩ Parent](#groupspeccustomrole)</sup></sup>



Reference to the custom role within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec.customRoles[index]
<sup><sup>[↩ Parent](#groupspec)</sup></sup>



Custom role applied to the group.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#groupspeccustomrolesindexresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to the custom role within the cluster.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Group.spec.customRoles[index].resourceRef
<sup><sup>[↩ Parent](#groupspeccustomrolesindex)</sup></sup>



Reference to the custom role within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec.members[index]
<sup><sup>[↩ Parent](#groupspec)</sup></sup>



User on Coralogix.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>userName</b></td>
        <td>string</td>
        <td>
          User's name.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Group.spec.scope
<sup><sup>[↩ Parent](#groupspec)</sup></sup>



Scope attached to the group.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#groupspecscoperesourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Scope reference.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Group.spec.scope.resourceRef
<sup><sup>[↩ Parent](#groupspecscope)</sup></sup>



Scope reference.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.status
<sup><sup>[↩ Parent](#group)</sup></sup>



GroupStatus defines the observed state of a Group.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#groupstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.status.conditions[index]
<sup><sup>[↩ Parent](#groupstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Integration
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Integration is the Schema for the integrations API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Integration</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#integrationspec">spec</a></b></td>
        <td>object</td>
        <td>
          IntegrationSpec defines the desired state of a Integration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#integrationstatus">status</a></b></td>
        <td>object</td>
        <td>
          IntegrationStatus defines the observed state of a Integration.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Integration.spec
<sup><sup>[↩ Parent](#integration)</sup></sup>



IntegrationSpec defines the desired state of a Integration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>integrationKey</b></td>
        <td>string</td>
        <td>
          The definition key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>version</b></td>
        <td>string</td>
        <td>
          The definition version.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>parameters</b></td>
        <td>object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#integrationspecparametersfromsecretkey">parametersFromSecret</a></b></td>
        <td>map[string]object</td>
        <td>
          IntegrationParametersFromSecret is a map of parameter names to references of Kubernetes
Secret keys whose values should be used as the parameter value at reconcile time.
Use this for sensitive parameters (API keys, service account keys, tokens, etc.)
so that secret material does not need to live in the manifest.

A given parameter name must appear in either Parameters or ParametersFromSecret,
not both. Only string-valued parameters are supported via this field; numeric,
boolean, and list-valued parameters must be set inline in Parameters.

If a SecretKeySelector has Optional set to true, a missing Secret or missing
key is silently skipped — the resulting Integration will be created or updated
in Coralogix without that parameter. Other read errors (RBAC, transient API
failures) still cause reconciliation to fail and retry.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Integration.spec.parametersFromSecret[key]
<sup><sup>[↩ Parent](#integrationspec)</sup></sup>



SecretKeySelector selects a key of a Secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Integration.status
<sup><sup>[↩ Parent](#integration)</sup></sup>



IntegrationStatus defines the observed state of a Integration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#integrationstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Integration.status.conditions[index]
<sup><sup>[↩ Parent](#integrationstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## IPAccess
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






IPAccess is the Schema for the ipaccesses API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>IPAccess</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#ipaccessspec">spec</a></b></td>
        <td>object</td>
        <td>
          IPAccessSpec defines the desired state of a IPAccess.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#ipaccessstatus">status</a></b></td>
        <td>object</td>
        <td>
          IPAccessStatus defines the observed state of a IPAccess.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccess.spec
<sup><sup>[↩ Parent](#ipaccess)</sup></sup>



IPAccessSpec defines the desired state of a IPAccess.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enableCoralogixCustomerSupportAccess</b></td>
        <td>enum</td>
        <td>
          The Coralogix customer support access setting.<br/>
          <br/>
            <i>Enum</i>: unspecified, disabled, enabled<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#ipaccessspecipaccessindex">ipAccess</a></b></td>
        <td>[]object</td>
        <td>
          The list of IP access entries.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccess.spec.ipAccess[index]
<sup><sup>[↩ Parent](#ipaccessspec)</sup></sup>



IPAccessIpAccess is the IpAccess object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>ipRange</b></td>
        <td>string</td>
        <td>
          The IP range in CIDR notation.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Whether this IP access entry is enabled.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          The name of the IP access entry.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccess.status
<sup><sup>[↩ Parent](#ipaccess)</sup></sup>



IPAccessStatus defines the observed state of a IPAccess.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#ipaccessstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccess.status.conditions[index]
<sup><sup>[↩ Parent](#ipaccessstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## OutboundWebhook
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






OutboundWebhook is the Schema for the outboundwebhooks API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>OutboundWebhook</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspec">spec</a></b></td>
        <td>object</td>
        <td>
          OutboundWebhookSpec defines the desired state of a OutboundWebhook.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookstatus">status</a></b></td>
        <td>object</td>
        <td>
          OutboundWebhookStatus defines the observed state of a OutboundWebhook.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec
<sup><sup>[↩ Parent](#outboundwebhook)</sup></sup>



OutboundWebhookSpec defines the desired state of a OutboundWebhook.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktype">outboundWebhookType</a></b></td>
        <td>object</td>
        <td>
          OutboundWebhookSpecOutboundWebhookType holds the outboundWebhookType fields of the released CR.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.genericWebhook) ? 1 : 0) + (has(self.slack) ? 1 : 0) + (has(self.pagerDuty) ? 1 : 0) + (has(self.sendLog) ? 1 : 0) + (has(self.emailGroup) ? 1 : 0) + (has(self.microsoftTeams) ? 1 : 0) + (has(self.jira) ? 1 : 0) + (has(self.opsgenie) ? 1 : 0) + (has(self.demisto) ? 1 : 0) + (has(self.awsEventBridge) ? 1 : 0) + (has(self.ibmEventNotifications) ? 1 : 0) + (has(self.msTeamsWorkflow) ? 1 : 0) == 1: Exactly one of genericWebhook, slack, pagerDuty, sendLog, emailGroup, microsoftTeams, jira, opsgenie, demisto, awsEventBridge, ibmEventNotifications, msTeamsWorkflow must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType
<sup><sup>[↩ Parent](#outboundwebhookspec)</sup></sup>



OutboundWebhookSpecOutboundWebhookType holds the outboundWebhookType fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeawseventbridge">awsEventBridge</a></b></td>
        <td>object</td>
        <td>
          Aws event bridge config.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypedemisto">demisto</a></b></td>
        <td>object</td>
        <td>
          Demisto config.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.url) != has(self.urlSecretKeyRef): Exactly one of url or urlSecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeemailgroup">emailGroup</a></b></td>
        <td>object</td>
        <td>
          Email group config.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypegenericwebhook">genericWebhook</a></b></td>
        <td>object</td>
        <td>
          Generic webhook config.<br/>
          <br/>
            <i>Validations</i>:<li>!has(self.headers) || !has(self.headersFromSecret) || self.headersFromSecret.all(k, !(k in self.headers)): A key of headers can have only one source</li><li>has(self.url) != has(self.urlSecretKeyRef): Exactly one of url or urlSecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeibmeventnotifications">ibmEventNotifications</a></b></td>
        <td>object</td>
        <td>
          Ibm event notifications config.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypejira">jira</a></b></td>
        <td>object</td>
        <td>
          Jira config.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.apiToken) != has(self.apiTokenSecretKeyRef): Exactly one of apiToken or apiTokenSecretKeyRef must be set</li><li>has(self.url) != has(self.urlSecretKeyRef): Exactly one of url or urlSecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypemicrosoftteams">microsoftTeams</a></b></td>
        <td>object</td>
        <td>
          Microsoft teams config.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.url) != has(self.urlSecretKeyRef): Exactly one of url or urlSecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypemsteamsworkflow">msTeamsWorkflow</a></b></td>
        <td>object</td>
        <td>
          Ms teams workflow config.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.url) != has(self.urlSecretKeyRef): Exactly one of url or urlSecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeopsgenie">opsgenie</a></b></td>
        <td>object</td>
        <td>
          Opsgenie config.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.url) != has(self.urlSecretKeyRef): Exactly one of url or urlSecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypepagerduty">pagerDuty</a></b></td>
        <td>object</td>
        <td>
          Pager duty config.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.serviceKey) != has(self.serviceKeySecretKeyRef): Exactly one of serviceKey or serviceKeySecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypesendlog">sendLog</a></b></td>
        <td>object</td>
        <td>
          Send log config.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.url) != has(self.urlSecretKeyRef): Exactly one of url or urlSecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeslack">slack</a></b></td>
        <td>object</td>
        <td>
          Slack config.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.url) != has(self.urlSecretKeyRef): Exactly one of url or urlSecretKeyRef must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.awsEventBridge
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Aws event bridge config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>detail</b></td>
        <td>string</td>
        <td>
          Detail.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>detailType</b></td>
        <td>string</td>
        <td>
          The detail type.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>eventBusArn</b></td>
        <td>string</td>
        <td>
          The event bus arn.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>roleName</b></td>
        <td>string</td>
        <td>
          The role name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>source</b></td>
        <td>string</td>
        <td>
          Source.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.demisto
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Demisto config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payload</b></td>
        <td>string</td>
        <td>
          Raw payload data.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>uuid</b></td>
        <td>string</td>
        <td>
          UUID. Required on Create and Update.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL.
Use urlSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypedemistourlsecretkeyref">urlSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.demisto.urlSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypedemisto)</sup></sup>



UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.emailGroup
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Email group config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>emailAddresses</b></td>
        <td>[]string</td>
        <td>
          Email addresses. The service removes duplicates and keeps the first occurrence order. If omitted on update, this list is cleared.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.genericWebhook
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Generic webhook config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>method</b></td>
        <td>enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: Unknown, Get, Post, Put<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>headers</b></td>
        <td>map[string]string</td>
        <td>
          The headers.
Use headersFromSecret for the values that are credentials.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypegenericwebhookheadersfromsecretkey">headersFromSecret</a></b></td>
        <td>map[string]object</td>
        <td>
          HeadersFromSecret maps a key of headers to a key of a Secret in the namespace of the custom resource. A key can have only one source.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>payload</b></td>
        <td>string</td>
        <td>
          Optional raw payload data. If set, it must not be empty.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL.
Use urlSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypegenericwebhookurlsecretkeyref">urlSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>uuid</b></td>
        <td>string</td>
        <td>
          UUID. Required on Create and Update.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.genericWebhook.headersFromSecret[key]
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypegenericwebhook)</sup></sup>



SecretKeySelector selects a key of a Secret.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.genericWebhook.urlSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypegenericwebhook)</sup></sup>



UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.ibmEventNotifications
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Ibm event notifications config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>endpointType</b></td>
        <td>enum</td>
        <td>
          Endpoint type.<br/>
          <br/>
            <i>Enum</i>: DefaultOrPublic, Private<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>eventNotificationsInstanceId</b></td>
        <td>string</td>
        <td>
          The event notifications instance id.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>regionId</b></td>
        <td>string</td>
        <td>
          The region id.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>sourceId</b></td>
        <td>string</td>
        <td>
          The source id.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>sourceName</b></td>
        <td>string</td>
        <td>
          The source name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.jira
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Jira config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>email</b></td>
        <td>string</td>
        <td>
          Email address.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>projectKey</b></td>
        <td>string</td>
        <td>
          The project key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>apiToken</b></td>
        <td>string</td>
        <td>
          Deprecated: use apiTokenSecretKeyRef for the Jira API token.
Use apiTokenSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypejiraapitokensecretkeyref">apiTokenSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          ApiTokenSecretKeyRef reads apiToken from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL.
Use urlSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypejiraurlsecretkeyref">urlSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.jira.apiTokenSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypejira)</sup></sup>



ApiTokenSecretKeyRef reads apiToken from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.jira.urlSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypejira)</sup></sup>



UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.microsoftTeams
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Microsoft teams config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL.
Use urlSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypemicrosoftteamsurlsecretkeyref">urlSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.microsoftTeams.urlSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypemicrosoftteams)</sup></sup>



UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.msTeamsWorkflow
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Ms teams workflow config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL.
Use urlSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypemsteamsworkflowurlsecretkeyref">urlSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.msTeamsWorkflow.urlSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypemsteamsworkflow)</sup></sup>



UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.opsgenie
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Opsgenie config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL.
Use urlSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeopsgenieurlsecretkeyref">urlSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.opsgenie.urlSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypeopsgenie)</sup></sup>



UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.pagerDuty
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Pager duty config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>serviceKey</b></td>
        <td>string</td>
        <td>
          Deprecated: use serviceKeySecretKeyRef for the PagerDuty service key.
Use serviceKeySecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypepagerdutyservicekeysecretkeyref">serviceKeySecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          ServiceKeySecretKeyRef reads serviceKey from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.pagerDuty.serviceKeySecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypepagerduty)</sup></sup>



ServiceKeySecretKeyRef reads serviceKey from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.sendLog
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Send log config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payload</b></td>
        <td>string</td>
        <td>
          Raw payload data.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL.
Use urlSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypesendlogurlsecretkeyref">urlSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>uuid</b></td>
        <td>string</td>
        <td>
          UUID. Required on Create and Update.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.sendLog.urlSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypesendlog)</sup></sup>



UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.slack
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktype)</sup></sup>



Slack config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeslackattachmentsindex">attachments</a></b></td>
        <td>[]object</td>
        <td>
          Attachments. The service keeps one item per type and does not preserve order. If omitted on update, this list is cleared.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeslackdigestsindex">digests</a></b></td>
        <td>[]object</td>
        <td>
          Digests. The service keeps one item per type and does not preserve order. If omitted on update, this list is cleared.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>url</b></td>
        <td>string</td>
        <td>
          URL.
Use urlSecretKeyRef when the value is a credential.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#outboundwebhookspecoutboundwebhooktypeslackurlsecretkeyref">urlSecretKeyRef</a></b></td>
        <td>object</td>
        <td>
          UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.slack.attachments[index]
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypeslack)</sup></sup>



OutboundWebhookAttachment is the Attachment object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>isActive</b></td>
        <td>boolean</td>
        <td>
          Whether this attachment is active. An omitted or false value is absent from Get responses.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.slack.digests[index]
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypeslack)</sup></sup>



OutboundWebhookDigest is the Digest object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>isActive</b></td>
        <td>boolean</td>
        <td>
          Whether this digest is active. An omitted or false value is absent from Get responses.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### OutboundWebhook.spec.outboundWebhookType.slack.urlSecretKeyRef
<sup><sup>[↩ Parent](#outboundwebhookspecoutboundwebhooktypeslack)</sup></sup>



UrlSecretKeyRef reads url from a key of a Secret in the namespace of the custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the secret to select from.  Must be a valid secret key.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the referent.
This field is effectively required, but due to backwards compatibility is
allowed to be empty. Instances of this type with an empty value here are
almost certainly wrong.
More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>optional</b></td>
        <td>boolean</td>
        <td>
          Specify whether the Secret or its key must be defined<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.status
<sup><sup>[↩ Parent](#outboundwebhook)</sup></sup>



OutboundWebhookStatus defines the observed state of a OutboundWebhook.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#outboundwebhookstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>externalId</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### OutboundWebhook.status.conditions[index]
<sup><sup>[↩ Parent](#outboundwebhookstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Preset
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Preset is the Schema for the presets API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Preset</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#presetspec">spec</a></b></td>
        <td>object</td>
        <td>
          PresetSpec defines the desired state of a Preset.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#presetstatus">status</a></b></td>
        <td>object</td>
        <td>
          PresetStatus defines the observed state of a Preset.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Preset.spec
<sup><sup>[↩ Parent](#preset)</sup></sup>



PresetSpec defines the desired state of a Preset.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>connectorType</b></td>
        <td>enum</td>
        <td>
          Connector type.<br/>
          <br/>
            <i>Enum</i>: slack, genericHttps, pagerDuty, email, pagerDutyIncidents, microsoftTeams, eventBridge, incidentIo, zendesk<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>entityType</b></td>
        <td>enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: alerts, cases<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>attachmentConfig</b></td>
        <td>enum</td>
        <td>
          Attachment config.<br/>
          <br/>
            <i>Enum</i>: AUTO, ENABLED, DISABLED<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#presetspecconfigoverridesindex">configOverrides</a></b></td>
        <td>[]object</td>
        <td>
          The config overrides.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>parentId</b></td>
        <td>string</td>
        <td>
          The parent id.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Preset.spec.configOverrides[index]
<sup><sup>[↩ Parent](#presetspec)</sup></sup>



PresetConfigOverrides is the ConfigOverrides object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#presetspecconfigoverridesindexconditiontype">conditionType</a></b></td>
        <td>object</td>
        <td>
          Field condition.condition type.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.matchEntityType) ? 1 : 0) + (has(self.matchEntityTypeAndSubType) ? 1 : 0) == 1: Exactly one of matchEntityType, matchEntityTypeAndSubType must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#presetspecconfigoverridesindexmessageconfig">messageConfig</a></b></td>
        <td>object</td>
        <td>
          Message config.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          Connector payload schema type.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Preset.spec.configOverrides[index].conditionType
<sup><sup>[↩ Parent](#presetspecconfigoverridesindex)</sup></sup>



Field condition.condition type.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>matchEntityType</b></td>
        <td>object</td>
        <td>
          Match entity type condition.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#presetspecconfigoverridesindexconditiontypematchentitytypeandsubtype">matchEntityTypeAndSubType</a></b></td>
        <td>object</td>
        <td>
          Match entity type and sub type condition.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Preset.spec.configOverrides[index].conditionType.matchEntityTypeAndSubType
<sup><sup>[↩ Parent](#presetspecconfigoverridesindexconditiontype)</sup></sup>



Match entity type and sub type condition.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>entitySubType</b></td>
        <td>string</td>
        <td>
          The entity sub type.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Preset.spec.configOverrides[index].messageConfig
<sup><sup>[↩ Parent](#presetspecconfigoverridesindex)</sup></sup>



Message config.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#presetspecconfigoverridesindexmessageconfigfieldsindex">fields</a></b></td>
        <td>[]object</td>
        <td>
          List of fields. The server does not keep the order of the fields, and a repeated field name keeps one entry.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Preset.spec.configOverrides[index].messageConfig.fields[index]
<sup><sup>[↩ Parent](#presetspecconfigoverridesindexmessageconfig)</sup></sup>



PresetNotificationCenterMessageConfigField is the notification_center.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The field name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Preset.status
<sup><sup>[↩ Parent](#preset)</sup></sup>



PresetStatus defines the observed state of a Preset.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#presetstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Preset.status.conditions[index]
<sup><sup>[↩ Parent](#presetstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## ProductAnalyticsSettings
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






ProductAnalyticsSettings is the Schema for the productanalyticssettings API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ProductAnalyticsSettings</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#productanalyticssettingsspec">spec</a></b></td>
        <td>object</td>
        <td>
          ProductAnalyticsSettingsSpec defines the desired state of a ProductAnalyticsSettings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#productanalyticssettingsstatus">status</a></b></td>
        <td>object</td>
        <td>
          ProductAnalyticsSettingsStatus defines the observed state of a ProductAnalyticsSettings.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ProductAnalyticsSettings.spec
<sup><sup>[↩ Parent](#productanalyticssettings)</sup></sup>



ProductAnalyticsSettingsSpec defines the desired state of a ProductAnalyticsSettings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Whether Product Analytics is enabled for the team.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ProductAnalyticsSettings.status
<sup><sup>[↩ Parent](#productanalyticssettings)</sup></sup>



ProductAnalyticsSettingsStatus defines the observed state of a ProductAnalyticsSettings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#productanalyticssettingsstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ProductAnalyticsSettings.status.conditions[index]
<sup><sup>[↩ Parent](#productanalyticssettingsstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## QuotaAllocationRuleSet
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






QuotaAllocationRuleSet is the Schema for the quotaallocationrulesets API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>QuotaAllocationRuleSet</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#quotaallocationrulesetspec">spec</a></b></td>
        <td>object</td>
        <td>
          QuotaAllocationRuleSetSpec defines the desired state of a QuotaAllocationRuleSet.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#quotaallocationrulesetstatus">status</a></b></td>
        <td>object</td>
        <td>
          QuotaAllocationRuleSetStatus defines the observed state of a QuotaAllocationRuleSet.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### QuotaAllocationRuleSet.spec
<sup><sup>[↩ Parent](#quotaallocationruleset)</sup></sup>



QuotaAllocationRuleSetSpec defines the desired state of a QuotaAllocationRuleSet.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#quotaallocationrulesetspecrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          Complete set of customer-managed quota allocation rules. The controller replaces the full customer-managed set on each reconcile. An empty list clears those rules. The controller preserves Coralogix-managed rules from the backend.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### QuotaAllocationRuleSet.spec.rules[index]
<sup><sup>[↩ Parent](#quotaallocationrulesetspec)</sup></sup>



QuotaAllocationRuleSetQuotaAllocationEntityTypeRule is the QuotaAllocationEntityTypeRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>allocation</b></td>
        <td>int or string</td>
        <td>
          The allocation. A percentage allocation (the default type) is between 0 and 100, and the percentages of the enabled rules must sum to at most 100. A locked units allocation is a non-negative number of units.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>canOverflow</b></td>
        <td>boolean</td>
        <td>
          The can overflow.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Whether this resource is enabled.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>entityType</b></td>
        <td>string</td>
        <td>
          The entity type.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>allocationType</b></td>
        <td>enum</td>
        <td>
          Determines whether allocation is interpreted as a percentage or locked units. Unspecified defaults to percentage for backwards compatibility.<br/>
          <br/>
            <i>Enum</i>: percentage, lockedUnits, unspecified<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### QuotaAllocationRuleSet.status
<sup><sup>[↩ Parent](#quotaallocationruleset)</sup></sup>



QuotaAllocationRuleSetStatus defines the observed state of a QuotaAllocationRuleSet.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#quotaallocationrulesetstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### QuotaAllocationRuleSet.status.conditions[index]
<sup><sup>[↩ Parent](#quotaallocationrulesetstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## RecordingRuleGroupSet
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






RecordingRuleGroupSet is the Schema for the recordingrulegroupsets API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>RecordingRuleGroupSet</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#recordingrulegroupsetspec">spec</a></b></td>
        <td>object</td>
        <td>
          RecordingRuleGroupSetSpec defines the desired state of a RecordingRuleGroupSet.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#recordingrulegroupsetstatus">status</a></b></td>
        <td>object</td>
        <td>
          RecordingRuleGroupSetStatus defines the observed state of a RecordingRuleGroupSet.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RecordingRuleGroupSet.spec
<sup><sup>[↩ Parent](#recordingrulegroupset)</sup></sup>



RecordingRuleGroupSetSpec defines the desired state of a RecordingRuleGroupSet.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#recordingrulegroupsetspecgroupsindex">groups</a></b></td>
        <td>[]object</td>
        <td>
          The rule groups of the set, in no particular order.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### RecordingRuleGroupSet.spec.groups[index]
<sup><sup>[↩ Parent](#recordingrulegroupsetspec)</sup></sup>



RecordingRuleGroupSetOutRuleGroup is the OutRuleGroup object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          The name of the group. Unique within the set.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>intervalSeconds</b></td>
        <td>integer</td>
        <td>
          How often the rules of the group are evaluated, in seconds. At least 60. An omitted interval is stored as 60, also on an update.<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Default</i>: 60<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>limit</b></td>
        <td>integer</td>
        <td>
          Limits the number of series that a rule of the group can produce. 0 means no limit. An omitted limit is stored as 0, also on an update.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#recordingrulegroupsetspecgroupsindexrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          List of rules.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RecordingRuleGroupSet.spec.groups[index].rules[index]
<sup><sup>[↩ Parent](#recordingrulegroupsetspecgroupsindex)</sup></sup>



RecordingRuleGroupSetOutRule is the OutRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>expr</b></td>
        <td>string</td>
        <td>
          The PromQL expression to evaluate. Every evaluation cycle evaluates it at the current time and records the result as a new set of time series with the metric name of `record`.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>record</b></td>
        <td>string</td>
        <td>
          The name of the time series to output to. Must be a valid metric name.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the recording rule expression. Allows late-arriving data to be ingested before evaluation. An omitted delay stays omitted, and 0 is stored as 0.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
            <i>Maximum</i>: 1.8e+06<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>labels</b></td>
        <td>map[string]string</td>
        <td>
          Labels to add or overwrite before storing the result. An omitted map is stored as an empty map.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RecordingRuleGroupSet.status
<sup><sup>[↩ Parent](#recordingrulegroupset)</sup></sup>



RecordingRuleGroupSetStatus defines the observed state of a RecordingRuleGroupSet.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#recordingrulegroupsetstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RecordingRuleGroupSet.status.conditions[index]
<sup><sup>[↩ Parent](#recordingrulegroupsetstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## RuleGroup
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






RuleGroup is the Schema for the rulegroups API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>RuleGroup</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#rulegroupspec">spec</a></b></td>
        <td>object</td>
        <td>
          RuleGroupSpec defines the desired state of a RuleGroup.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupstatus">status</a></b></td>
        <td>object</td>
        <td>
          RuleGroupStatus defines the observed state of a RuleGroup.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RuleGroup.spec
<sup><sup>[↩ Parent](#rulegroup)</sup></sup>



RuleGroupSpec defines the desired state of a RuleGroup.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>active</b></td>
        <td>boolean</td>
        <td>
          Whether the group is enabled. Defaults to true.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>applications</b></td>
        <td>[]string</td>
        <td>
          Rules will execute on logs that match the these applications.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>creator</b></td>
        <td>string</td>
        <td>
          Free-form name of the creator, as the client sent it. A request without it stores an empty string, but a response can omit it.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description. Defaults to an empty string.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>hidden</b></td>
        <td>boolean</td>
        <td>
          A free-form flag for clients, for example to hide the group in a UI. The service stores and returns it and does not act on it. Defaults to false.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>order</b></td>
        <td>integer</td>
        <td>
          Rank of the group among the rule groups of the company. Defaults to 1 when a request omits it. A request with 0 places the group last. Creating or updating a group does not shift the other groups, and groups can share an order: concurrent create requests can receive the same order. The service renumbers the groups later: deleting a group lowers the order of every group with a higher order by 1, and reordering the groups in the Coralogix UI sets the order of every group to its position, 1 to N. Do not treat an order that a client sent as stable: read it from a get or list response.<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 1<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severities</b></td>
        <td>[]enum</td>
        <td>
          Rules will execute on logs that match the these severities.<br/>
          <br/>
            <i>Enum</i>: Debug, Verbose, Info, Warning, Error, Critical<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindex">subgroups</a></b></td>
        <td>[]object</td>
        <td>
          The rule subgroups, sorted by order.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>subsystems</b></td>
        <td>[]string</td>
        <td>
          Rules will execute on logs that match the these subsystems.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index]
<sup><sup>[↩ Parent](#rulegroupspec)</sup></sup>



RuleGroupRuleSubgroup is the RuleSubgroup object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>active</b></td>
        <td>boolean</td>
        <td>
          Whether the subgroup is enabled. Defaults to true.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          Ignored. The API assigns the id of a subgroup.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>order</b></td>
        <td>integer</td>
        <td>
          Ignored. The order of a subgroup is its position in the list.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules of the subgroup, sorted by order.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index]
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindex)</sup></sup>



RuleGroupRulesV1Rule is the rules.v1.Rule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>active</b></td>
        <td>boolean</td>
        <td>
          Whether the rule is enabled. Defaults to true.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexblock">block</a></b></td>
        <td>object</td>
        <td>
          Block parameters. Blocks every log that matches the regular expression.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description. Defaults to an empty string.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexextract">extract</a></b></td>
        <td>object</td>
        <td>
          Extract parameters. The named capture groups of the regular expression become fields of the log.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexextracttimestamp">extractTimestamp</a></b></td>
        <td>object</td>
        <td>
          Extract timestamp parameters. Sets the log timestamp from the source field.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexjsonextract">jsonExtract</a></b></td>
        <td>object</td>
        <td>
          Json extract parameters. Copies the value of a JSON key into a log field.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexjsonstringify">jsonStringify</a></b></td>
        <td>object</td>
        <td>
          Json stringify parameters. Writes the source field as a JSON string to the destination field.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexparse">parse</a></b></td>
        <td>object</td>
        <td>
          Parse parameters. Parses the source field with a regular expression and writes the named capture groups to the destination field.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexparsejsonfield">parseJsonField</a></b></td>
        <td>object</td>
        <td>
          Json parse parameters. Parses the JSON string in the source field into an object in the destination field.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexremovefields">removeFields</a></b></td>
        <td>object</td>
        <td>
          Remove fields parameters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#rulegroupspecsubgroupsindexrulesindexreplace">replace</a></b></td>
        <td>object</td>
        <td>
          Replace parameters. Replaces the text that the regular expression matches.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].block
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Block parameters. Blocks every log that matches the regular expression.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>regex</b></td>
        <td>string</td>
        <td>
          The regular expression. Logs that match it are blocked. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The field the rule reads: `text`, a `text.<field>` path, or one of `applicationName`, `subsystemName`, `computerName`, `category`, `className`, `methodName`, `threadId`, and `severity`. A rule that deletes its source field must read a `text.<field>` path.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>blockingAllMatchingBlocks</b></td>
        <td>boolean</td>
        <td>
          Block Logic. If true or not set - blocking all matching blocks, if false - blocking all non-matching blocks.<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>keepBlockedLogs</b></td>
        <td>boolean</td>
        <td>
          Whether the logs that the rule blocks are kept as low-priority logs instead of being dropped.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].extract
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Extract parameters. The named capture groups of the regular expression become fields of the log.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>regex</b></td>
        <td>string</td>
        <td>
          The regular expression, with named capture groups, applied to the source field. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The field the rule reads: `text`, a `text.<field>` path, or one of `applicationName`, `subsystemName`, `computerName`, `category`, `className`, `methodName`, `threadId`, and `severity`. A rule that deletes its source field must read a `text.<field>` path.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].extractTimestamp
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Extract timestamp parameters. Sets the log timestamp from the source field.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldFormatStandard</b></td>
        <td>enum</td>
        <td>
          Format standard. The zero value `FORMAT_STANDARD_STRFTIME_OR_UNSPECIFIED` means strftime.<br/>
          <br/>
            <i>Enum</i>: Strftime, JavaSDF, Golang, SecondTS, MilliTS, MicroTS, NanoTS<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The field the rule reads: `text`, a `text.<field>` path, or one of `applicationName`, `subsystemName`, `computerName`, `category`, `className`, `methodName`, `threadId`, and `severity`. A rule that deletes its source field must read a `text.<field>` path.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeFormat</b></td>
        <td>string</td>
        <td>
          The time format, in the syntax that `standard` names. The service accepts an empty string, for example with a standard that has no format.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timezone</b></td>
        <td>string</td>
        <td>
          IANA time zone name, for example Europe/London, applied when the timestamp has no zone of its own. Empty means UTC.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].jsonExtract
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Json extract parameters. Copies the value of a JSON key into a log field.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>destinationField</b></td>
        <td>enum</td>
        <td>
          Destination field. The zero value `DESTINATION_FIELD_CATEGORY_OR_UNSPECIFIED` means the category field.<br/>
          <br/>
            <i>Enum</i>: Category, CLASSNAME, METHODNAME, THREADID, SEVERITY<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>jsonKey</b></td>
        <td>string</td>
        <td>
          The JSON key whose value is copied. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].jsonStringify
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Json stringify parameters. Writes the source field as a JSON string to the destination field.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>destinationField</b></td>
        <td>string</td>
        <td>
          The field that receives the result. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The field the rule reads: `text`, a `text.<field>` path, or one of `applicationName`, `subsystemName`, `computerName`, `category`, `className`, `methodName`, `threadId`, and `severity`. A rule that deletes its source field must read a `text.<field>` path.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>keepSourceField</b></td>
        <td>boolean</td>
        <td>
          Determines whether to keep or to delete the source field. When false, the rule removes the source field.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].parse
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Parse parameters. Parses the source field with a regular expression and writes the named capture groups to the destination field.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>destinationField</b></td>
        <td>string</td>
        <td>
          The field that receives the result. An empty string writes to the source field.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>regex</b></td>
        <td>string</td>
        <td>
          The regular expression, with named capture groups, applied to the source field. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The field the rule reads: `text`, a `text.<field>` path, or one of `applicationName`, `subsystemName`, `computerName`, `category`, `className`, `methodName`, `threadId`, and `severity`. A rule that deletes its source field must read a `text.<field>` path.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].parseJsonField
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Json parse parameters. Parses the JSON string in the source field into an object in the destination field.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>destinationField</b></td>
        <td>string</td>
        <td>
          The field that receives the result. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>keepDestinationField</b></td>
        <td>boolean</td>
        <td>
          Determines whether to keep or to delete the destination field. When false, the result replaces a value that the destination field already has.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>keepSourceField</b></td>
        <td>boolean</td>
        <td>
          Determines whether to keep or to delete the source field. When false, the rule removes the source field.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The field the rule reads: `text`, a `text.<field>` path, or one of `applicationName`, `subsystemName`, `computerName`, `category`, `className`, `methodName`, `threadId`, and `severity`. A rule that deletes its source field must read a `text.<field>` path.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].removeFields
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Remove fields parameters.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>excludedFields</b></td>
        <td>[]string</td>
        <td>
          The fields to remove from the log. At least one.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### RuleGroup.spec.subgroups[index].rules[index].replace
<sup><sup>[↩ Parent](#rulegroupspecsubgroupsindexrulesindex)</sup></sup>



Replace parameters. Replaces the text that the regular expression matches.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>destinationField</b></td>
        <td>string</td>
        <td>
          The field that receives the result. An empty string writes to the source field.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>regex</b></td>
        <td>string</td>
        <td>
          The regular expression that selects the text to replace. Must not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>replacementString</b></td>
        <td>string</td>
        <td>
          The text that replaces each match. An empty string removes the match.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>sourceField</b></td>
        <td>string</td>
        <td>
          The field the rule reads: `text`, a `text.<field>` path, or one of `applicationName`, `subsystemName`, `computerName`, `category`, `className`, `methodName`, `threadId`, and `severity`. A rule that deletes its source field must read a `text.<field>` path.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### RuleGroup.status
<sup><sup>[↩ Parent](#rulegroup)</sup></sup>



RuleGroupStatus defines the observed state of a RuleGroup.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#rulegroupstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### RuleGroup.status.conditions[index]
<sup><sup>[↩ Parent](#rulegroupstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## SavedFunnel
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






SavedFunnel is the Schema for the savedfunnels API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>SavedFunnel</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspec">spec</a></b></td>
        <td>object</td>
        <td>
          SavedFunnelSpec defines the desired state of a SavedFunnel.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelstatus">status</a></b></td>
        <td>object</td>
        <td>
          SavedFunnelStatus defines the observed state of a SavedFunnel.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec
<sup><sup>[↩ Parent](#savedfunnel)</sup></sup>



SavedFunnelSpec defines the desired state of a SavedFunnel.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>appName</b></td>
        <td>string</td>
        <td>
          RUM application the funnel belongs to.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: spec.appName is immutable</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinition">definition</a></b></td>
        <td>object</td>
        <td>
          Mode, conversion window, and steps of the funnel.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name of the funnel. Does not have to be unique.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspectimerange">timeRange</a></b></td>
        <td>object</td>
        <td>
          Time range of the funnel.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.calendar) ? 1 : 0) + (has(self.fixed) ? 1 : 0) + (has(self.relativeMinutes) ? 1 : 0) == 1: Exactly one of calendar, fixed, relativeMinutes must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecbreakdown">breakdown</a></b></td>
        <td>object</td>
        <td>
          Breakdown of the funnel by a session dimension. Absent when not set.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Session filters applied to every step. Empty when not set.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition
<sup><sup>[↩ Parent](#savedfunnelspec)</sup></sup>



Mode, conversion window, and steps of the funnel.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>mode</b></td>
        <td>enum</td>
        <td>
          What the funnel counts: users, sessions, or accounts. FUNNEL_MODE_UNSPECIFIED returns 400.<br/>
          <br/>
            <i>Enum</i>: users, sessions, accounts<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindex">steps</a></b></td>
        <td>[]object</td>
        <td>
          Steps of the funnel, in funnel order. Steps must happen in this order, and other views and actions may happen in between. The same view or action may appear in two steps. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>conversionWindow</b></td>
        <td>string</td>
        <td>
          Maximum time from the first step to the last step, in whole seconds, such as "3600s". A fraction of a second returns 400. Absent means no window.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index]
<sup><sup>[↩ Parent](#savedfunnelspecdefinition)</sup></sup>



SavedFunnelFunnelStep is the FunnelStep object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          Conditions of the step, combined with OR. Their order has no meaning. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>stepId</b></td>
        <td>string</td>
        <td>
          ID of the step, unique within the funnel. A duplicate returns 400. Steps saved in the Coralogix UI read as s1, s2, and so on, by position.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>label</b></td>
        <td>string</td>
        <td>
          Display label of the step. Empty when not set.<br/>
          <br/>
            <i>Default</i>: <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index]
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindex)</sup></sup>



SavedFunnelStepCondition is the StepCondition object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexaction">action</a></b></td>
        <td>object</td>
        <td>
          Matches a user action on an element.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexview">view</a></b></td>
        <td>object</td>
        <td>
          Matches a visit to a page.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindex)</sup></sup>



Matches a user action on an element.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionelement">element</a></b></td>
        <td>object</td>
        <td>
          Condition on the target element. Requires event: element without event returns 400.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionevent">event</a></b></td>
        <td>object</td>
        <td>
          Condition on the event name. Absent matches any event.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Filters that narrow this action condition only. Empty when not set.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.element
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexaction)</sup></sup>



Condition on the target element. Requires event: element without event returns 400.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          Matching operator. STRING_CONDITION_OPERATOR_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: equal, notEqual, contains, notContains, startWith, notStartWith, endWith, notEndWith<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Values to match. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.event
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexaction)</sup></sup>



Condition on the event name. Absent matches any event.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          Matching operator. STRING_CONDITION_OPERATOR_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: equal, notEqual, contains, notContains, startWith, notStartWith, endWith, notEndWith<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Values to match. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.filters[index]
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexaction)</sup></sup>



SavedFunnelActionFilter is the ActionFilter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexboolfilter">boolFilter</a></b></td>
        <td>object</td>
        <td>
          A boolean field with the value the action must have.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexnumericfilter">numericFilter</a></b></td>
        <td>object</td>
        <td>
          A numeric field with the condition the action must match.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexstringfilter">stringFilter</a></b></td>
        <td>object</td>
        <td>
          A string field with the condition the action must match.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.filters[index].boolFilter
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindex)</sup></sup>



A boolean field with the value the action must have.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Boolean field to filter on. BOOL_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: hasSessionReplay, hasScreenshot, isRageClick, isDeadClick<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>boolean</td>
        <td>
          Value the field must have.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.filters[index].numericFilter
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindex)</sup></sup>



A numeric field with the condition the action must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexnumericfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the numeric field must match.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.max) ? 1 : 0) + (has(self.min) ? 1 : 0) + (has(self.range) ? 1 : 0) == 1: Exactly one of max, min, range must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Numeric field to filter on. ACTION_NUMERIC_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: errorCount, longTaskCount, crashCount, resourceCount, rageClickCount, deadClickCount<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.filters[index].numericFilter.condition
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexnumericfilter)</sup></sup>



Condition the numeric field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>max</b></td>
        <td>string</td>
        <td>
          Matches values less than or equal to max.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>min</b></td>
        <td>string</td>
        <td>
          Matches values greater than or equal to min.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexnumericfilterconditionrange">range</a></b></td>
        <td>object</td>
        <td>
          Matches values from lower to upper, both included.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.filters[index].numericFilter.condition.range
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexnumericfiltercondition)</sup></sup>



Matches values from lower to upper, both included.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lower</b></td>
        <td>string</td>
        <td>
          Lowest matching value, included. Must not be greater than upper.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>upper</b></td>
        <td>string</td>
        <td>
          Highest matching value, included.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.filters[index].stringFilter
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindex)</sup></sup>



A string field with the condition the action must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexstringfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          String field to filter on. STRING_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: urlSchema, urlSubdomain, urlDomain, urlHost, urlPath, urlTemplate, referrerSchema, referrerSubdomain, referrerDomain, referrerHost, referrerPath, referrerUrl, sessionId, userId, userEmail, userName, cxUserId, accountId, accountName, viewId, platform, environment, appVersion, cxSdkVersion, browserName, browserVersion, browserMajorVersion, os, osMajorVersion, osVersion, deviceType, deviceName, deviceBrand, deviceModel, deviceArchitecture, countryName, cityName, continentName, ip, userAgent, appName, clicksElementFingerprint<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].action.filters[index].stringFilter.condition
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexactionfiltersindexstringfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          Matching operator. STRING_CONDITION_OPERATOR_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: equal, notEqual, contains, notContains, startWith, notStartWith, endWith, notEndWith<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Values to match. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindex)</sup></sup>



Matches a visit to a page.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Filters that narrow this page view condition only. Empty when not set.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexviewname">name</a></b></td>
        <td>object</td>
        <td>
          Condition on the page name. Absent matches any page view.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view.filters[index]
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexview)</sup></sup>



SavedFunnelViewFilter is the ViewFilter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexboolfilter">boolFilter</a></b></td>
        <td>object</td>
        <td>
          A boolean field with the value it must have.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexnumericfilter">numericFilter</a></b></td>
        <td>object</td>
        <td>
          A numeric field with the condition it must match.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexstringfilter">stringFilter</a></b></td>
        <td>object</td>
        <td>
          A string field with the condition it must match.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view.filters[index].boolFilter
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindex)</sup></sup>



A boolean field with the value it must have.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Boolean field to filter on. BOOL_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: hasSessionReplay, hasScreenshot, isRageClick, isDeadClick<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>boolean</td>
        <td>
          Value the field must have.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view.filters[index].numericFilter
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindex)</sup></sup>



A numeric field with the condition it must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexnumericfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.max) ? 1 : 0) + (has(self.min) ? 1 : 0) + (has(self.range) ? 1 : 0) == 1: Exactly one of max, min, range must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Numeric field to filter on. NUMERIC_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: errorCount, actionCount, longTaskCount, crashCount, resourceCount, scrollDepthPercentage, viewportWidth, viewportHeight, rageClickCount, deadClickCount<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view.filters[index].numericFilter.condition
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexnumericfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>max</b></td>
        <td>string</td>
        <td>
          Matches values less than or equal to max.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>min</b></td>
        <td>string</td>
        <td>
          Matches values greater than or equal to min.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexnumericfilterconditionrange">range</a></b></td>
        <td>object</td>
        <td>
          Matches values from lower to upper, both included.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view.filters[index].numericFilter.condition.range
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexnumericfiltercondition)</sup></sup>



Matches values from lower to upper, both included.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lower</b></td>
        <td>string</td>
        <td>
          Lowest matching value, included. Must not be greater than upper.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>upper</b></td>
        <td>string</td>
        <td>
          Highest matching value, included.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view.filters[index].stringFilter
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindex)</sup></sup>



A string field with the condition it must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexstringfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          String field to filter on. STRING_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: urlSchema, urlSubdomain, urlDomain, urlHost, urlPath, urlTemplate, referrerSchema, referrerSubdomain, referrerDomain, referrerHost, referrerPath, referrerUrl, sessionId, userId, userEmail, userName, cxUserId, accountId, accountName, viewId, platform, environment, appVersion, cxSdkVersion, browserName, browserVersion, browserMajorVersion, os, osMajorVersion, osVersion, deviceType, deviceName, deviceBrand, deviceModel, deviceArchitecture, countryName, cityName, continentName, ip, userAgent, appName, clicksElementFingerprint<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view.filters[index].stringFilter.condition
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexviewfiltersindexstringfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          Matching operator. STRING_CONDITION_OPERATOR_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: equal, notEqual, contains, notContains, startWith, notStartWith, endWith, notEndWith<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Values to match. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.definition.steps[index].conditions[index].view.name
<sup><sup>[↩ Parent](#savedfunnelspecdefinitionstepsindexconditionsindexview)</sup></sup>



Condition on the page name. Absent matches any page view.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          Matching operator. STRING_CONDITION_OPERATOR_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: equal, notEqual, contains, notContains, startWith, notStartWith, endWith, notEndWith<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Values to match. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.timeRange
<sup><sup>[↩ Parent](#savedfunnelspec)</sup></sup>



Time range of the funnel.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>calendar</b></td>
        <td>enum</td>
        <td>
          Named calendar window, resolved in the viewer's timezone. CALENDAR_WINDOW_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: today, yesterday<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspectimerangefixed">fixed</a></b></td>
        <td>object</td>
        <td>
          Absolute time range between two timestamps.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>relativeMinutes</b></td>
        <td>string</td>
        <td>
          Number of minutes back from now.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.timeRange.fixed
<sup><sup>[↩ Parent](#savedfunnelspectimerange)</sup></sup>



Absolute time range between two timestamps.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fromTimestampMs</b></td>
        <td>string</td>
        <td>
          Start of the range, in Unix milliseconds. Inclusive: events at exactly this time are in the range.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>toTimestampMs</b></td>
        <td>string</td>
        <td>
          End of the range, in Unix milliseconds. Exclusive: events at exactly this time are not in the range, so consecutive ranges can share a boundary.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.breakdown
<sup><sup>[↩ Parent](#savedfunnelspec)</sup></sup>



Breakdown of the funnel by a session dimension. Absent when not set.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Session dimension to split by. BREAKDOWN_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: accountId, accountName, platform, environment, appVersion, cxSdkVersion, browserName, os, osVersion, deviceType, countryName, cityName, continentName<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>limit</b></td>
        <td>integer</td>
        <td>
          Maximum number of groups to return, top groups by first step count.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 1<br/>
            <i>Maximum</i>: 1000<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.filters[index]
<sup><sup>[↩ Parent](#savedfunnelspec)</sup></sup>



SavedFunnelViewFilter is the ViewFilter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecfiltersindexboolfilter">boolFilter</a></b></td>
        <td>object</td>
        <td>
          A boolean field with the value it must have.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecfiltersindexnumericfilter">numericFilter</a></b></td>
        <td>object</td>
        <td>
          A numeric field with the condition it must match.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecfiltersindexstringfilter">stringFilter</a></b></td>
        <td>object</td>
        <td>
          A string field with the condition it must match.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.filters[index].boolFilter
<sup><sup>[↩ Parent](#savedfunnelspecfiltersindex)</sup></sup>



A boolean field with the value it must have.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Boolean field to filter on. BOOL_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: hasSessionReplay, hasScreenshot, isRageClick, isDeadClick<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>boolean</td>
        <td>
          Value the field must have.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.filters[index].numericFilter
<sup><sup>[↩ Parent](#savedfunnelspecfiltersindex)</sup></sup>



A numeric field with the condition it must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecfiltersindexnumericfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.max) ? 1 : 0) + (has(self.min) ? 1 : 0) + (has(self.range) ? 1 : 0) == 1: Exactly one of max, min, range must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Numeric field to filter on. NUMERIC_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: errorCount, actionCount, longTaskCount, crashCount, resourceCount, scrollDepthPercentage, viewportWidth, viewportHeight, rageClickCount, deadClickCount<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.filters[index].numericFilter.condition
<sup><sup>[↩ Parent](#savedfunnelspecfiltersindexnumericfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>max</b></td>
        <td>string</td>
        <td>
          Matches values less than or equal to max.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>min</b></td>
        <td>string</td>
        <td>
          Matches values greater than or equal to min.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedfunnelspecfiltersindexnumericfilterconditionrange">range</a></b></td>
        <td>object</td>
        <td>
          Matches values from lower to upper, both included.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.filters[index].numericFilter.condition.range
<sup><sup>[↩ Parent](#savedfunnelspecfiltersindexnumericfiltercondition)</sup></sup>



Matches values from lower to upper, both included.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lower</b></td>
        <td>string</td>
        <td>
          Lowest matching value, included. Must not be greater than upper.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>upper</b></td>
        <td>string</td>
        <td>
          Highest matching value, included.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.filters[index].stringFilter
<sup><sup>[↩ Parent](#savedfunnelspecfiltersindex)</sup></sup>



A string field with the condition it must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelspecfiltersindexstringfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          String field to filter on. STRING_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: urlSchema, urlSubdomain, urlDomain, urlHost, urlPath, urlTemplate, referrerSchema, referrerSubdomain, referrerDomain, referrerHost, referrerPath, referrerUrl, sessionId, userId, userEmail, userName, cxUserId, accountId, accountName, viewId, platform, environment, appVersion, cxSdkVersion, browserName, browserVersion, browserMajorVersion, os, osMajorVersion, osVersion, deviceType, deviceName, deviceBrand, deviceModel, deviceArchitecture, countryName, cityName, continentName, ip, userAgent, appName, clicksElementFingerprint<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.spec.filters[index].stringFilter.condition
<sup><sup>[↩ Parent](#savedfunnelspecfiltersindexstringfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          Matching operator. STRING_CONDITION_OPERATOR_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: equal, notEqual, contains, notContains, startWith, notStartWith, endWith, notEndWith<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Values to match. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedFunnel.status
<sup><sup>[↩ Parent](#savedfunnel)</sup></sup>



SavedFunnelStatus defines the observed state of a SavedFunnel.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedfunnelstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedFunnel.status.conditions[index]
<sup><sup>[↩ Parent](#savedfunnelstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## SavedHeatmap
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






SavedHeatmap is the Schema for the savedheatmaps API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>SavedHeatmap</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#savedheatmapspec">spec</a></b></td>
        <td>object</td>
        <td>
          SavedHeatmapSpec defines the desired state of a SavedHeatmap.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedheatmapstatus">status</a></b></td>
        <td>object</td>
        <td>
          SavedHeatmapStatus defines the observed state of a SavedHeatmap.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec
<sup><sup>[↩ Parent](#savedheatmap)</sup></sup>



SavedHeatmapSpec defines the desired state of a SavedHeatmap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>appName</b></td>
        <td>string</td>
        <td>
          RUM application the heatmap belongs to.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: spec.appName is immutable</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>mode</b></td>
        <td>enum</td>
        <td>
          Kind of heatmap visualization shown for the page view.<br/>
          <br/>
            <i>Enum</i>: topElements, clickMap, scrollMap<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name of the heatmap. Does not have to be unique.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#savedheatmapspectimerange">timeRange</a></b></td>
        <td>object</td>
        <td>
          Time range of the heatmap.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.calendar) ? 1 : 0) + (has(self.fixed) ? 1 : 0) + (has(self.relativeMinutes) ? 1 : 0) == 1: Exactly one of calendar, fixed, relativeMinutes must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>viewName</b></td>
        <td>string</td>
        <td>
          Name of the page view the heatmap covers.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>actionNameFilter</b></td>
        <td>enum</td>
        <td>
          Which clicks the heatmap includes.<br/>
          <br/>
            <i>Enum</i>: allClicks, namedOnly, unnamedOnly<br/>
            <i>Default</i>: allClicks<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedheatmapspecfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Session filters of the heatmap. Empty when not set.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>snapshotId</b></td>
        <td>string</td>
        <td>
          ID of the page snapshot the heatmap is drawn on. Absent when the heatmap has no snapshot.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.timeRange
<sup><sup>[↩ Parent](#savedheatmapspec)</sup></sup>



Time range of the heatmap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>calendar</b></td>
        <td>enum</td>
        <td>
          Named calendar window, resolved in the viewer's timezone. CALENDAR_WINDOW_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: today, yesterday<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedheatmapspectimerangefixed">fixed</a></b></td>
        <td>object</td>
        <td>
          Absolute time range between two timestamps.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>relativeMinutes</b></td>
        <td>string</td>
        <td>
          Number of minutes back from now.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.timeRange.fixed
<sup><sup>[↩ Parent](#savedheatmapspectimerange)</sup></sup>



Absolute time range between two timestamps.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fromTimestampMs</b></td>
        <td>string</td>
        <td>
          Start of the range, in Unix milliseconds. Inclusive: events at exactly this time are in the range.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>toTimestampMs</b></td>
        <td>string</td>
        <td>
          End of the range, in Unix milliseconds. Exclusive: events at exactly this time are not in the range, so consecutive ranges can share a boundary.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.filters[index]
<sup><sup>[↩ Parent](#savedheatmapspec)</sup></sup>



SavedHeatmapViewFilter is the ViewFilter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedheatmapspecfiltersindexboolfilter">boolFilter</a></b></td>
        <td>object</td>
        <td>
          A boolean field with the value it must have.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedheatmapspecfiltersindexnumericfilter">numericFilter</a></b></td>
        <td>object</td>
        <td>
          A numeric field with the condition it must match.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedheatmapspecfiltersindexstringfilter">stringFilter</a></b></td>
        <td>object</td>
        <td>
          A string field with the condition it must match.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.filters[index].boolFilter
<sup><sup>[↩ Parent](#savedheatmapspecfiltersindex)</sup></sup>



A boolean field with the value it must have.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Boolean field to filter on. BOOL_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: hasSessionReplay, hasScreenshot, isRageClick, isDeadClick<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>boolean</td>
        <td>
          Value the field must have.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.filters[index].numericFilter
<sup><sup>[↩ Parent](#savedheatmapspecfiltersindex)</sup></sup>



A numeric field with the condition it must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedheatmapspecfiltersindexnumericfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.max) ? 1 : 0) + (has(self.min) ? 1 : 0) + (has(self.range) ? 1 : 0) == 1: Exactly one of max, min, range must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Numeric field to filter on. NUMERIC_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: errorCount, actionCount, longTaskCount, crashCount, resourceCount, scrollDepthPercentage, viewportWidth, viewportHeight, rageClickCount, deadClickCount<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.filters[index].numericFilter.condition
<sup><sup>[↩ Parent](#savedheatmapspecfiltersindexnumericfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>max</b></td>
        <td>string</td>
        <td>
          Matches values less than or equal to max.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>min</b></td>
        <td>string</td>
        <td>
          Matches values greater than or equal to min.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedheatmapspecfiltersindexnumericfilterconditionrange">range</a></b></td>
        <td>object</td>
        <td>
          Matches values from lower to upper, both included.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.filters[index].numericFilter.condition.range
<sup><sup>[↩ Parent](#savedheatmapspecfiltersindexnumericfiltercondition)</sup></sup>



Matches values from lower to upper, both included.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lower</b></td>
        <td>string</td>
        <td>
          Lowest matching value, included. Must not be greater than upper.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>upper</b></td>
        <td>string</td>
        <td>
          Highest matching value, included.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.filters[index].stringFilter
<sup><sup>[↩ Parent](#savedheatmapspecfiltersindex)</sup></sup>



A string field with the condition it must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedheatmapspecfiltersindexstringfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          String field to filter on. STRING_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: urlSchema, urlSubdomain, urlDomain, urlHost, urlPath, urlTemplate, referrerSchema, referrerSubdomain, referrerDomain, referrerHost, referrerPath, referrerUrl, sessionId, userId, userEmail, userName, cxUserId, accountId, accountName, viewId, platform, environment, appVersion, cxSdkVersion, browserName, browserVersion, browserMajorVersion, os, osMajorVersion, osVersion, deviceType, deviceName, deviceBrand, deviceModel, deviceArchitecture, countryName, cityName, continentName, ip, userAgent, appName, clicksElementFingerprint<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedHeatmap.spec.filters[index].stringFilter.condition
<sup><sup>[↩ Parent](#savedheatmapspecfiltersindexstringfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          Matching operator. STRING_CONDITION_OPERATOR_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: equal, notEqual, contains, notContains, startWith, notStartWith, endWith, notEndWith<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Values to match. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedHeatmap.status
<sup><sup>[↩ Parent](#savedheatmap)</sup></sup>



SavedHeatmapStatus defines the observed state of a SavedHeatmap.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedheatmapstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedHeatmap.status.conditions[index]
<sup><sup>[↩ Parent](#savedheatmapstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## SavedPathway
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






SavedPathway is the Schema for the savedpathways API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>SavedPathway</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#savedpathwayspec">spec</a></b></td>
        <td>object</td>
        <td>
          SavedPathwaySpec defines the desired state of a SavedPathway.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedpathwaystatus">status</a></b></td>
        <td>object</td>
        <td>
          SavedPathwayStatus defines the observed state of a SavedPathway.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedPathway.spec
<sup><sup>[↩ Parent](#savedpathway)</sup></sup>



SavedPathwaySpec defines the desired state of a SavedPathway.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>appName</b></td>
        <td>string</td>
        <td>
          RUM application the pathway belongs to.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: spec.appName is immutable</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name of the pathway. Does not have to be unique.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#savedpathwayspectimerange">timeRange</a></b></td>
        <td>object</td>
        <td>
          Time range of the pathway.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.calendar) ? 1 : 0) + (has(self.fixed) ? 1 : 0) + (has(self.relativeMinutes) ? 1 : 0) == 1: Exactly one of calendar, fixed, relativeMinutes must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>view</b></td>
        <td>string</td>
        <td>
          View (page) the paths are traced from.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>direction</b></td>
        <td>enum</td>
        <td>
          Whether the paths show the pages after or before view.<br/>
          <br/>
            <i>Enum</i>: after, before<br/>
            <i>Default</i>: after<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedpathwayspecfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Session filters of the pathway. Empty when not set.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>pagesCount</b></td>
        <td>integer</td>
        <td>
          Number of pages after or before view in each path.<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Default</i>: 5<br/>
            <i>Minimum</i>: 1<br/>
            <i>Maximum</i>: 2.147483647e+09<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>topN</b></td>
        <td>integer</td>
        <td>
          Number of paths shown, most common first.<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Default</i>: 20<br/>
            <i>Minimum</i>: 1<br/>
            <i>Maximum</i>: 2.147483647e+09<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedPathway.spec.timeRange
<sup><sup>[↩ Parent](#savedpathwayspec)</sup></sup>



Time range of the pathway.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>calendar</b></td>
        <td>enum</td>
        <td>
          Named calendar window, resolved in the viewer's timezone. CALENDAR_WINDOW_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: today, yesterday<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedpathwayspectimerangefixed">fixed</a></b></td>
        <td>object</td>
        <td>
          Absolute time range between two timestamps.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>relativeMinutes</b></td>
        <td>string</td>
        <td>
          Number of minutes back from now.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedPathway.spec.timeRange.fixed
<sup><sup>[↩ Parent](#savedpathwayspectimerange)</sup></sup>



Absolute time range between two timestamps.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fromTimestampMs</b></td>
        <td>string</td>
        <td>
          Start of the range, in Unix milliseconds. Inclusive: events at exactly this time are in the range.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>toTimestampMs</b></td>
        <td>string</td>
        <td>
          End of the range, in Unix milliseconds. Exclusive: events at exactly this time are not in the range, so consecutive ranges can share a boundary.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedPathway.spec.filters[index]
<sup><sup>[↩ Parent](#savedpathwayspec)</sup></sup>



SavedPathwayViewFilter is the ViewFilter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedpathwayspecfiltersindexboolfilter">boolFilter</a></b></td>
        <td>object</td>
        <td>
          A boolean field with the value it must have.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedpathwayspecfiltersindexnumericfilter">numericFilter</a></b></td>
        <td>object</td>
        <td>
          A numeric field with the condition it must match.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedpathwayspecfiltersindexstringfilter">stringFilter</a></b></td>
        <td>object</td>
        <td>
          A string field with the condition it must match.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedPathway.spec.filters[index].boolFilter
<sup><sup>[↩ Parent](#savedpathwayspecfiltersindex)</sup></sup>



A boolean field with the value it must have.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Boolean field to filter on. BOOL_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: hasSessionReplay, hasScreenshot, isRageClick, isDeadClick<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>boolean</td>
        <td>
          Value the field must have.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedPathway.spec.filters[index].numericFilter
<sup><sup>[↩ Parent](#savedpathwayspecfiltersindex)</sup></sup>



A numeric field with the condition it must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedpathwayspecfiltersindexnumericfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.max) ? 1 : 0) + (has(self.min) ? 1 : 0) + (has(self.range) ? 1 : 0) == 1: Exactly one of max, min, range must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          Numeric field to filter on. NUMERIC_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: errorCount, actionCount, longTaskCount, crashCount, resourceCount, scrollDepthPercentage, viewportWidth, viewportHeight, rageClickCount, deadClickCount<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedPathway.spec.filters[index].numericFilter.condition
<sup><sup>[↩ Parent](#savedpathwayspecfiltersindexnumericfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>max</b></td>
        <td>string</td>
        <td>
          Matches values less than or equal to max.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>min</b></td>
        <td>string</td>
        <td>
          Matches values greater than or equal to min.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#savedpathwayspecfiltersindexnumericfilterconditionrange">range</a></b></td>
        <td>object</td>
        <td>
          Matches values from lower to upper, both included.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedPathway.spec.filters[index].numericFilter.condition.range
<sup><sup>[↩ Parent](#savedpathwayspecfiltersindexnumericfiltercondition)</sup></sup>



Matches values from lower to upper, both included.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lower</b></td>
        <td>string</td>
        <td>
          Lowest matching value, included. Must not be greater than upper.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>upper</b></td>
        <td>string</td>
        <td>
          Highest matching value, included.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedPathway.spec.filters[index].stringFilter
<sup><sup>[↩ Parent](#savedpathwayspecfiltersindex)</sup></sup>



A string field with the condition it must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedpathwayspecfiltersindexstringfiltercondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition the field must match.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>field</b></td>
        <td>enum</td>
        <td>
          String field to filter on. STRING_FILTER_FIELD_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: urlSchema, urlSubdomain, urlDomain, urlHost, urlPath, urlTemplate, referrerSchema, referrerSubdomain, referrerDomain, referrerHost, referrerPath, referrerUrl, sessionId, userId, userEmail, userName, cxUserId, accountId, accountName, viewId, platform, environment, appVersion, cxSdkVersion, browserName, browserVersion, browserMajorVersion, os, osMajorVersion, osVersion, deviceType, deviceName, deviceBrand, deviceModel, deviceArchitecture, countryName, cityName, continentName, ip, userAgent, appName, clicksElementFingerprint<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedPathway.spec.filters[index].stringFilter.condition
<sup><sup>[↩ Parent](#savedpathwayspecfiltersindexstringfilter)</sup></sup>



Condition the field must match.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          Matching operator. STRING_CONDITION_OPERATOR_UNSPECIFIED is rejected.<br/>
          <br/>
            <i>Enum</i>: equal, notEqual, contains, notContains, startWith, notStartWith, endWith, notEndWith<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Values to match. At least one is required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SavedPathway.status
<sup><sup>[↩ Parent](#savedpathway)</sup></sup>



SavedPathwayStatus defines the observed state of a SavedPathway.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#savedpathwaystatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SavedPathway.status.conditions[index]
<sup><sup>[↩ Parent](#savedpathwaystatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Scope
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Scope is the Schema for the scopes API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Scope</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#scopespec">spec</a></b></td>
        <td>object</td>
        <td>
          ScopeSpec defines the desired state of a Scope.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#scopestatus">status</a></b></td>
        <td>object</td>
        <td>
          ScopeStatus defines the observed state of a Scope.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Scope.spec
<sup><sup>[↩ Parent](#scope)</sup></sup>



ScopeSpec defines the desired state of a Scope.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>defaultExpression</b></td>
        <td>enum</td>
        <td>
          Default expression with a version tag, for example `<v1>true` or `<v1>false`.<br/>
          <br/>
            <i>Enum</i>: <v1>true, <v1>false<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#scopespecfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Filters applied by this scope. The CR needs at least one.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Display name of the scope. An empty name is stored and returned as an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Scope.spec.filters[index]
<sup><sup>[↩ Parent](#scopespec)</sup></sup>



ScopesV1Filter is the scopes.v1.Filter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>entityType</b></td>
        <td>enum</td>
        <td>
          Entity type of the filter. The API rejects `unspecified`.<br/>
          <br/>
            <i>Enum</i>: unspecified, logs, spans<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>expression</b></td>
        <td>string</td>
        <td>
          Expression with a version tag, for example `<v1>true`. Omitted or empty expressions are rejected.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Scope.status
<sup><sup>[↩ Parent](#scope)</sup></sup>



ScopeStatus defines the observed state of a Scope.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#scopestatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Scope.status.conditions[index]
<sup><sup>[↩ Parent](#scopestatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## SLO
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






SLO is the Schema for the slos API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>SLO</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#slospec">spec</a></b></td>
        <td>object</td>
        <td>
          SLOSpec defines the desired state of a SLO.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.sliType) ? 1 : 0) + (has(self.sliDefinition) ? 1 : 0) == 1: Exactly one of sliType, sliDefinition must be set</li><li>!(has(self.productType) && self.productType == 'apm') || has(self.sliDefinition) || (has(self.sliType) && has(self.sliType.apmSli)): productType 'apm' requires sliType.apmSli</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slostatus">status</a></b></td>
        <td>object</td>
        <td>
          SLOStatus defines the observed state of a SLO.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec
<sup><sup>[↩ Parent](#slo)</sup></sup>



SLOSpec defines the desired state of a SLO.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable display name for the SLO. Required. A missing or empty name is rejected.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>targetThresholdPercentage</b></td>
        <td>int or string</td>
        <td>
          Target compliance percentage threshold for the SLO (e.g., 99.9 for three nines).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecwindow">window</a></b></td>
        <td>object</td>
        <td>
          SLOSpecWindow holds the window fields of the released CR.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Human-readable description of the SLO.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>labels</b></td>
        <td>map[string]string</td>
        <td>
          List of labels.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecownershiptags">ownershipTags</a></b></td>
        <td>object</td>
        <td>
          Service, environment, and team ownership configuration for the SLO group and its permutations.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>productType</b></td>
        <td>enum</td>
        <td>
          Product type: APM for application performance monitoring SLOs, UNSPECIFIED for manual/custom SLOs<br/>
          <br/>
            <i>Enum</i>: unspecified, apm<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinition">sliDefinition</a></b></td>
        <td>object</td>
        <td>
          Definition of the SLI: how it counts (request-based or window-based) and where its values come from (custom metric queries or APM). Replaces the deprecated `requestBasedMetricSli`, `windowBasedMetricSli` and `apmSli`. A request must set either `sliDefinition` or one of the deprecated fields. When `sliDefinition` is set, it takes precedence and the deprecated fields are ignored. Responses always include `sliDefinition`, and also include the matching deprecated field when the SLI can be expressed with it.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.requestBased) ? 1 : 0) + (has(self.windowBased) ? 1 : 0) == 1: Exactly one of requestBased, windowBased must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslitype">sliType</a></b></td>
        <td>object</td>
        <td>
          SLOSpecSliType holds the sliType fields of the released CR.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.requestBasedMetric) ? 1 : 0) + (has(self.windowBasedMetric) ? 1 : 0) + (has(self.apmSli) ? 1 : 0) == 1: Exactly one of requestBasedMetric, windowBasedMetric, apmSli must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.window
<sup><sup>[↩ Parent](#slospec)</sup></sup>



SLOSpecWindow holds the window fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>timeFrame</b></td>
        <td>enum</td>
        <td>
          Rolling evaluation window (fixed-duration lookback).<br/>
          <br/>
            <i>Enum</i>: unspecified, 7d, 14d, 21d, 28d, 90d<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.ownershipTags
<sup><sup>[↩ Parent](#slospec)</sup></sup>



Service, environment, and team ownership configuration for the SLO group and its permutations.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slospecownershiptagsenvironment">environment</a></b></td>
        <td>object</td>
        <td>
          Ownership for one dimension (service, environment, or team). static_values are group-wide (broad) assignments. label_keys are metric label names whose values are read per permutation (label-driven). Both may be set; when both lists are empty, that dimension is unset.<br/>
          <br/>
            <i>Validations</i>:<li>!(has(self.staticValues) && self.staticValues.size() > 0 && has(self.labelKeys) && self.labelKeys.size() > 0): Use either staticValues or labelKeys, not both</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecownershiptagsservice">service</a></b></td>
        <td>object</td>
        <td>
          Ownership for one dimension (service, environment, or team). static_values are group-wide (broad) assignments. label_keys are metric label names whose values are read per permutation (label-driven). Both may be set; when both lists are empty, that dimension is unset.<br/>
          <br/>
            <i>Validations</i>:<li>!(has(self.staticValues) && self.staticValues.size() > 0 && has(self.labelKeys) && self.labelKeys.size() > 0): Use either staticValues or labelKeys, not both</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecownershiptagsteam">team</a></b></td>
        <td>object</td>
        <td>
          Ownership for one dimension (service, environment, or team). static_values are group-wide (broad) assignments. label_keys are metric label names whose values are read per permutation (label-driven). Both may be set; when both lists are empty, that dimension is unset.<br/>
          <br/>
            <i>Validations</i>:<li>!(has(self.staticValues) && self.staticValues.size() > 0 && has(self.labelKeys) && self.labelKeys.size() > 0): Use either staticValues or labelKeys, not both</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.ownershipTags.environment
<sup><sup>[↩ Parent](#slospecownershiptags)</sup></sup>



Ownership for one dimension (service, environment, or team). static_values are group-wide (broad) assignments. label_keys are metric label names whose values are read per permutation (label-driven). Both may be set; when both lists are empty, that dimension is unset.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>labelKeys</b></td>
        <td>[]string</td>
        <td>
          Metric label names to use as sources (label-driven). Actual values come from series at query time. Empty if not using label-driven for this dimension.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>staticValues</b></td>
        <td>[]string</td>
        <td>
          Group-wide static values (broad). Empty if not using broad for this dimension.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.ownershipTags.service
<sup><sup>[↩ Parent](#slospecownershiptags)</sup></sup>



Ownership for one dimension (service, environment, or team). static_values are group-wide (broad) assignments. label_keys are metric label names whose values are read per permutation (label-driven). Both may be set; when both lists are empty, that dimension is unset.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>labelKeys</b></td>
        <td>[]string</td>
        <td>
          Metric label names to use as sources (label-driven). Actual values come from series at query time. Empty if not using label-driven for this dimension.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>staticValues</b></td>
        <td>[]string</td>
        <td>
          Group-wide static values (broad). Empty if not using broad for this dimension.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.ownershipTags.team
<sup><sup>[↩ Parent](#slospecownershiptags)</sup></sup>



Ownership for one dimension (service, environment, or team). static_values are group-wide (broad) assignments. label_keys are metric label names whose values are read per permutation (label-driven). Both may be set; when both lists are empty, that dimension is unset.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>labelKeys</b></td>
        <td>[]string</td>
        <td>
          Metric label names to use as sources (label-driven). Actual values come from series at query time. Empty if not using label-driven for this dimension.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>staticValues</b></td>
        <td>[]string</td>
        <td>
          Group-wide static values (broad). Empty if not using broad for this dimension.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition
<sup><sup>[↩ Parent](#slospec)</sup></sup>



Definition of the SLI: how it counts (request-based or window-based) and where its values come from (custom metric queries or APM). Replaces the deprecated `requestBasedMetricSli`, `windowBasedMetricSli` and `apmSli`. A request must set either `sliDefinition` or one of the deprecated fields. When `sliDefinition` is set, it takes precedence and the deprecated fields are ignored. Responses always include `sliDefinition`, and also include the matching deprecated field when the SLI can be expressed with it.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slospecslidefinitionrequestbased">requestBased</a></b></td>
        <td>object</td>
        <td>
          Count per request: the SLI is the ratio of good events to total events over the SLO time frame.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.apm) ? 1 : 0) + (has(self.custom) ? 1 : 0) == 1: Exactly one of apm, custom must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionwindowbased">windowBased</a></b></td>
        <td>object</td>
        <td>
          Count per time window: the SLI is the ratio of good windows to all windows over the SLO time frame.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.custom) ? 1 : 0) + (has(self.apm) ? 1 : 0) == 1: Exactly one of custom, apm must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.requestBased
<sup><sup>[↩ Parent](#slospecslidefinition)</sup></sup>



Count per request: the SLI is the ratio of good events to total events over the SLO time frame.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slospecslidefinitionrequestbasedapm">apm</a></b></td>
        <td>object</td>
        <td>
          Good and total events generated from APM span data for the selected services.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionrequestbasedcustom">custom</a></b></td>
        <td>object</td>
        <td>
          Custom metric queries for the good and total events.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.requestBased.apm
<sup><sup>[↩ Parent](#slospecslidefinitionrequestbased)</sup></sup>



Good and total events generated from APM span data for the selected services.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slospecslidefinitionrequestbasedapmselector">selector</a></b></td>
        <td>object</td>
        <td>
          Services and filters to count spans of. Required.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>availability</b></td>
        <td>object</td>
        <td>
          A span is good when it has no error.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionrequestbasedapmlatency">latency</a></b></td>
        <td>object</td>
        <td>
          A span is good when its duration is <= `thresholdMs`. With the `APM_SOURCE_E2M` metric source, any `thresholdMs` is accepted. With `APM_SOURCE_SPAN_METRICS`, `thresholdMs` must be one of the bucket bounds of the selected service's span duration histogram; rejected otherwise.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.requestBased.apm.selector
<sup><sup>[↩ Parent](#slospecslidefinitionrequestbasedapm)</sup></sup>



Services and filters to count spans of. Required.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>services</b></td>
        <td>[]string</td>
        <td>
          Service names to monitor. Required. Exactly one service.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionrequestbasedapmselectorfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Filters on the labels of the APM metrics, narrowing the spans they cover. At most 20, each with at most 50 values, and keys and values of at most 256 characters. With the `APM_SOURCE_E2M` metric source, keys must be labels of the account's service catalog span duration metric; others are rejected.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupingKeys</b></td>
        <td>[]string</td>
        <td>
          Labels to group SLO results by. At most 6. With the `APM_SOURCE_E2M` metric source, each must be a label of the account's service catalog span duration metric; others are rejected.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.requestBased.apm.selector.filters[index]
<sup><sup>[↩ Parent](#slospecslidefinitionrequestbasedapmselector)</sup></sup>



SLOApmFilterAtSpecSliDefinitionRequestBasedApmSelectorFilters8d0adc330ae1 is the ApmFilter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Label/tag name to filter on. Required. A missing or empty key is rejected.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>matchOperator</b></td>
        <td>enum</td>
        <td>
          How literals on `key` are compared. Every item in `apmSli.filters` must use the same mode: all implicit (legacy) or all explicit — mixing modes in one list is rejected. Implicit: omitted or `APM_FILTER_MATCH_OPERATOR_UNSPECIFIED` on every item — multiple items with the same `key` OR-merge literals with exact (IS) comparison; sending `UNSPECIFIED` is equivalent to omitting the field (neither is stored as explicit `IS`). Explicit: `APM_FILTER_MATCH_OPERATOR_IS`, `STARTS_WITH`, `ENDS_WITH`, or `INCLUDES` on every item — each item is a separate AND criterion; OR applies only among literals in that item (explicit `IS` differs from implicit when several items share a `key`). Items on different keys are AND-combined. Pattern operators use literal substring matching (not caller-supplied regex). Applies only when the item has at least one literal: non-empty `values`, or deprecated `value` when `values` is omitted or empty (non-empty `values` takes precedence over `value`); otherwise rejected.<br/>
          <br/>
            <i>Enum</i>: unspecified, is, startsWith, endsWith, includes<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Preferred: multiple values to match (OR semantics, e.g. status IN [500, 503])<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.requestBased.apm.latency
<sup><sup>[↩ Parent](#slospecslidefinitionrequestbasedapm)</sup></sup>



A span is good when its duration is <= `thresholdMs`. With the `APM_SOURCE_E2M` metric source, any `thresholdMs` is accepted. With `APM_SOURCE_SPAN_METRICS`, `thresholdMs` must be one of the bucket bounds of the selected service's span duration histogram; rejected otherwise.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>thresholdMs</b></td>
        <td>int or string</td>
        <td>
          Latency threshold in milliseconds, greater than 0, with at most 3 decimal places (whole microseconds). A span is good when its duration is <= this value. Required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.requestBased.custom
<sup><sup>[↩ Parent](#slospecslidefinitionrequestbased)</sup></sup>



Custom metric queries for the good and total events.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slospecslidefinitionrequestbasedcustomgoodevents">goodEvents</a></b></td>
        <td>object</td>
        <td>
          Definition of a metric used in SLOs<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionrequestbasedcustomtotalevents">totalEvents</a></b></td>
        <td>object</td>
        <td>
          Definition of a metric used in SLOs<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>groupByLabels</b></td>
        <td>[]string</td>
        <td>
          GroupByLabels has no effect. The Coralogix API derives the SLO grouping itself and
the value is never sent. The field is kept because removing it would break existing
resources.
Deprecated: ignored by the operator and by the API.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.requestBased.custom.goodEvents
<sup><sup>[↩ Parent](#slospecslidefinitionrequestbasedcustom)</sup></sup>



Definition of a metric used in SLOs

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          Query string. Required. A missing or empty query is rejected.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.requestBased.custom.totalEvents
<sup><sup>[↩ Parent](#slospecslidefinitionrequestbasedcustom)</sup></sup>



Definition of a metric used in SLOs

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          Query string. Required. A missing or empty query is rejected.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased
<sup><sup>[↩ Parent](#slospecslidefinition)</sup></sup>



Count per time window: the SLI is the ratio of good windows to all windows over the SLO time frame.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>window</b></td>
        <td>enum</td>
        <td>
          Size of each evaluated time window. Required.<br/>
          <br/>
            <i>Enum</i>: 1m, 5m<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionwindowbasedapm">apm</a></b></td>
        <td>object</td>
        <td>
          Window value generated from APM span data for the selected services.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.availability) ? 1 : 0) + (has(self.latency) ? 1 : 0) == 1: Exactly one of availability, latency must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionwindowbasedcustom">custom</a></b></td>
        <td>object</td>
        <td>
          Custom metric query yielding the value of each window, and how it is compared to a threshold.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>missingDataStrategy</b></td>
        <td>enum</td>
        <td>
          How a window without data is counted.<br/>
          <br/>
            <i>Enum</i>: uncounted, good, bad<br/>
            <i>Default</i>: uncounted<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased.apm
<sup><sup>[↩ Parent](#slospecslidefinitionwindowbased)</sup></sup>



Window value generated from APM span data for the selected services.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slospecslidefinitionwindowbasedapmselector">selector</a></b></td>
        <td>object</td>
        <td>
          Services and filters to aggregate spans of. Required.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionwindowbasedapmavailability">availability</a></b></td>
        <td>object</td>
        <td>
          Each window's value is its ratio of spans without an error, from 0 to 1. A window is good when its value is >= `thresholdRatio`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionwindowbasedapmlatency">latency</a></b></td>
        <td>object</td>
        <td>
          Each window's value is its aggregated span duration, in milliseconds. A window is good when its value is <= `thresholdMs`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased.apm.selector
<sup><sup>[↩ Parent](#slospecslidefinitionwindowbasedapm)</sup></sup>



Services and filters to aggregate spans of. Required.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>services</b></td>
        <td>[]string</td>
        <td>
          Service names to monitor. Required. Exactly one service.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionwindowbasedapmselectorfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Filters on the labels of the APM metrics, narrowing the spans they cover. At most 20, each with at most 50 values, and keys and values of at most 256 characters. With the `APM_SOURCE_E2M` metric source, keys must be labels of the account's service catalog span duration metric; others are rejected.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupingKeys</b></td>
        <td>[]string</td>
        <td>
          Labels to group SLO results by. At most 6. With the `APM_SOURCE_E2M` metric source, each must be a label of the account's service catalog span duration metric; others are rejected.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased.apm.selector.filters[index]
<sup><sup>[↩ Parent](#slospecslidefinitionwindowbasedapmselector)</sup></sup>



SLOApmFilterAtSpecSliDefinitionRequestBasedApmSelectorFilters8d0adc330ae1 is the ApmFilter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Label/tag name to filter on. Required. A missing or empty key is rejected.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>matchOperator</b></td>
        <td>enum</td>
        <td>
          How literals on `key` are compared. Every item in `apmSli.filters` must use the same mode: all implicit (legacy) or all explicit — mixing modes in one list is rejected. Implicit: omitted or `APM_FILTER_MATCH_OPERATOR_UNSPECIFIED` on every item — multiple items with the same `key` OR-merge literals with exact (IS) comparison; sending `UNSPECIFIED` is equivalent to omitting the field (neither is stored as explicit `IS`). Explicit: `APM_FILTER_MATCH_OPERATOR_IS`, `STARTS_WITH`, `ENDS_WITH`, or `INCLUDES` on every item — each item is a separate AND criterion; OR applies only among literals in that item (explicit `IS` differs from implicit when several items share a `key`). Items on different keys are AND-combined. Pattern operators use literal substring matching (not caller-supplied regex). Applies only when the item has at least one literal: non-empty `values`, or deprecated `value` when `values` is omitted or empty (non-empty `values` takes precedence over `value`); otherwise rejected.<br/>
          <br/>
            <i>Enum</i>: unspecified, is, startsWith, endsWith, includes<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Preferred: multiple values to match (OR semantics, e.g. status IN [500, 503])<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased.apm.availability
<sup><sup>[↩ Parent](#slospecslidefinitionwindowbasedapm)</sup></sup>



Each window's value is its ratio of spans without an error, from 0 to 1. A window is good when its value is >= `thresholdRatio`.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>thresholdRatio</b></td>
        <td>int or string</td>
        <td>
          Availability threshold as a ratio from 0 to 1 (not a percentage). A window is good when its value is >= this value. Required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased.apm.latency
<sup><sup>[↩ Parent](#slospecslidefinitionwindowbasedapm)</sup></sup>



Each window's value is its aggregated span duration, in milliseconds. A window is good when its value is <= `thresholdMs`.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>thresholdMs</b></td>
        <td>int or string</td>
        <td>
          Latency threshold in milliseconds, with at most 3 decimal places (whole microseconds). A window is good when its aggregated duration is <= this value. Required. Should be greater than 0; 0 is accepted only for compatibility and is deprecated.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>average</b></td>
        <td>object</td>
        <td>
          Aggregate by the mean span duration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionwindowbasedapmlatencyquantile">quantile</a></b></td>
        <td>object</td>
        <td>
          Aggregate by a percentile of span durations. `percentile` is required, greater than 0 and at most 1; omitting it is the same as sending 0, which is rejected.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased.apm.latency.quantile
<sup><sup>[↩ Parent](#slospecslidefinitionwindowbasedapmlatency)</sup></sup>



Aggregate by a percentile of span durations. `percentile` is required, greater than 0 and at most 1; omitting it is the same as sending 0, which is rejected.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>percentile</b></td>
        <td>int or string</td>
        <td>
          Percentile for latency SLOs (0.95 = P95, 0.99 = P99)<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased.custom
<sup><sup>[↩ Parent](#slospecslidefinitionwindowbased)</sup></sup>



Custom metric query yielding the value of each window, and how it is compared to a threshold.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>comparisonOperator</b></td>
        <td>enum</td>
        <td>
          How each window's value is compared to `threshold`. Required.<br/>
          <br/>
            <i>Enum</i>: greaterThan, greaterThanOrEquals, lessThan, lessThanOrEquals<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecslidefinitionwindowbasedcustomquery">query</a></b></td>
        <td>object</td>
        <td>
          Query yielding the value of each window. Required.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          Value each window is compared to, in the unit of the query's result. Required.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.spec.sliDefinition.windowBased.custom.query
<sup><sup>[↩ Parent](#slospecslidefinitionwindowbasedcustom)</sup></sup>



Query yielding the value of each window. Required.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          Query string. Required. A missing or empty query is rejected.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.spec.sliType
<sup><sup>[↩ Parent](#slospec)</sup></sup>



SLOSpecSliType holds the sliType fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slospecslitypeapmsli">apmSli</a></b></td>
        <td>object</td>
        <td>
          Definition of an APM-based SLI with automatic query generation<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslityperequestbasedmetric">requestBasedMetric</a></b></td>
        <td>object</td>
        <td>
          Definition of a request-based SLI based on metrics<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslitypewindowbasedmetric">windowBasedMetric</a></b></td>
        <td>object</td>
        <td>
          Definition of a window-based SLI based on metrics<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.apmSli
<sup><sup>[↩ Parent](#slospecslitype)</sup></sup>



Definition of an APM-based SLI with automatic query generation

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>services</b></td>
        <td>[]string</td>
        <td>
          List of service names to monitor. Required. At least one service; an empty list is rejected.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>errorConfig</b></td>
        <td>object</td>
        <td>
          Configuration for error-based APM SLI<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslitypeapmslifiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          Additional label-based filters to apply to the metrics<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupingKeys</b></td>
        <td>[]string</td>
        <td>
          Labels to group SLO results by<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslitypeapmslilatencyconfig">latencyConfig</a></b></td>
        <td>object</td>
        <td>
          Configuration for latency-based APM SLI<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.apmSli.filters[index]
<sup><sup>[↩ Parent](#slospecslitypeapmsli)</sup></sup>



SLOApmFilter is the ApmFilter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Label/tag name to filter on. Required. A missing or empty key is rejected.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>matchOperator</b></td>
        <td>enum</td>
        <td>
          How literals on `key` are compared. Every item in `apmSli.filters` must use the same mode: all implicit (legacy) or all explicit — mixing modes in one list is rejected. Implicit: omitted or `APM_FILTER_MATCH_OPERATOR_UNSPECIFIED` on every item — multiple items with the same `key` OR-merge literals with exact (IS) comparison; sending `UNSPECIFIED` is equivalent to omitting the field (neither is stored as explicit `IS`). Explicit: `APM_FILTER_MATCH_OPERATOR_IS`, `STARTS_WITH`, `ENDS_WITH`, or `INCLUDES` on every item — each item is a separate AND criterion; OR applies only among literals in that item (explicit `IS` differs from implicit when several items share a `key`). Items on different keys are AND-combined. Pattern operators use literal substring matching (not caller-supplied regex). Applies only when the item has at least one literal: non-empty `values`, or deprecated `value` when `values` is omitted or empty (non-empty `values` takes precedence over `value`); otherwise rejected.<br/>
          <br/>
            <i>Enum</i>: unspecified, is, startsWith, endsWith, includes<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          Preferred: multiple values to match (OR semantics, e.g. status IN [500, 503])<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.apmSli.latencyConfig
<sup><sup>[↩ Parent](#slospecslitypeapmsli)</sup></sup>



Configuration for latency-based APM SLI

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>timeWindow</b></td>
        <td>enum</td>
        <td>
          Time window for latency calculations. Required. Omitting it is rejected.<br/>
          <br/>
            <i>Enum</i>: 1m, 5m<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>average</b></td>
        <td>object</td>
        <td>
          Average/mean-based latency measurement<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#slospecslitypeapmslilatencyconfigquantile">quantile</a></b></td>
        <td>object</td>
        <td>
          Quantile/percentile-based latency measurement<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          Threshold in milliseconds. Good when latency <= threshold, bad when latency > threshold.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.apmSli.latencyConfig.quantile
<sup><sup>[↩ Parent](#slospecslitypeapmslilatencyconfig)</sup></sup>



Quantile/percentile-based latency measurement

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>percentile</b></td>
        <td>int or string</td>
        <td>
          Percentile for latency SLOs (0.95 = P95, 0.99 = P99)<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.requestBasedMetric
<sup><sup>[↩ Parent](#slospecslitype)</sup></sup>



Definition of a request-based SLI based on metrics

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slospecslityperequestbasedmetricgoodevents">goodEvents</a></b></td>
        <td>object</td>
        <td>
          Definition of a metric used in SLOs<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecslityperequestbasedmetrictotalevents">totalEvents</a></b></td>
        <td>object</td>
        <td>
          Definition of a metric used in SLOs<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>groupByLabels</b></td>
        <td>[]string</td>
        <td>
          GroupByLabels has no effect. The Coralogix API derives the SLO grouping itself and
the value is never sent. The field is kept because removing it would break existing
resources.
Deprecated: ignored by the operator and by the API.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.requestBasedMetric.goodEvents
<sup><sup>[↩ Parent](#slospecslityperequestbasedmetric)</sup></sup>



Definition of a metric used in SLOs

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          Query string. Required. A missing or empty query is rejected.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.requestBasedMetric.totalEvents
<sup><sup>[↩ Parent](#slospecslityperequestbasedmetric)</sup></sup>



Definition of a metric used in SLOs

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          Query string. Required. A missing or empty query is rejected.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.windowBasedMetric
<sup><sup>[↩ Parent](#slospecslitype)</sup></sup>



Definition of a window-based SLI based on metrics

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>comparisonOperator</b></td>
        <td>enum</td>
        <td>
          Comparison operator.<br/>
          <br/>
            <i>Enum</i>: greaterThan, greaterThanOrEquals, lessThan, lessThanOrEquals<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#slospecslitypewindowbasedmetricquery">query</a></b></td>
        <td>object</td>
        <td>
          Definition of a metric used in SLOs<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>window</b></td>
        <td>enum</td>
        <td>
          Window slo window.<br/>
          <br/>
            <i>Enum</i>: 1m, 5m<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>missingDataStrategy</b></td>
        <td>enum</td>
        <td>
          Missing data strategy.<br/>
          <br/>
            <i>Enum</i>: uncounted, good, bad<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          Threshold value.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.spec.sliType.windowBasedMetric.query
<sup><sup>[↩ Parent](#slospecslitypewindowbasedmetric)</sup></sup>



Definition of a metric used in SLOs

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          Query string. Required. A missing or empty query is rejected.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### SLO.status
<sup><sup>[↩ Parent](#slo)</sup></sup>



SLOStatus defines the observed state of a SLO.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#slostatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>revision</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### SLO.status.conditions[index]
<sup><sup>[↩ Parent](#slostatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## TCOLogsPolicies
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






TCOLogsPolicies is the Schema for the tcologspolicies API.
NOTE: The TCOLogsPolicies is the whole list of the API. Each write replaces every item of the list,
so an item that the spec does not have is removed. Deleting the TCOLogsPolicies removes every item.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>TCOLogsPolicies</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesspec">spec</a></b></td>
        <td>object</td>
        <td>
          TCOLogsPoliciesSpec defines the desired state of a TCOLogsPolicies.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesstatus">status</a></b></td>
        <td>object</td>
        <td>
          TCOLogsPoliciesStatus defines the observed state of a TCOLogsPolicies.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec
<sup><sup>[↩ Parent](#tcologspolicies)</sup></sup>



TCOLogsPoliciesSpec defines the desired state of a TCOLogsPolicies.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindex">policies</a></b></td>
        <td>[]object</td>
        <td>
          List of policies.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index]
<sup><sup>[↩ Parent](#tcologspoliciesspec)</sup></sup>



TCOLogsPoliciesPolicy is the Policy object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable name for the policy. Only Latin-1 characters are accepted.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindexapplications">applications</a></b></td>
        <td>object</td>
        <td>
          Rule.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindexarchiveretention">archiveRetention</a></b></td>
        <td>object</td>
        <td>
          Archive retention.
It refers to a ArchiveRetention by backend id, backend name, or custom resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Optional free-text description of the policy's purpose. Only Latin-1 characters are accepted. A policy that `POST /dataplans/policies/v1` created without a description returns an empty string. A policy that an atomic overwrite created without a description can return none.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>disabled</b></td>
        <td>boolean</td>
        <td>
          Indicates whether the policy is actively evaluated and applied. A create or atomic-overwrite request sets it as the opposite of its `disabled` value; `PUT /dataplans/policies/v1` sets `enabled` directly.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>dpxlExpression</b></td>
        <td>string</td>
        <td>
          The DataPrime expression that selects the data. It starts with a version tag, for example `<v1> $d.severity == 'INFO'`; the service rejects an expression without one.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          TCO priority level assigned to a policy, controlling how data is routed and archived.<br/>
          <br/>
            <i>Enum</i>: block, low, medium, high<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindexpriorityoverride">priorityOverride</a></b></td>
        <td>object</td>
        <td>
          Priority override.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severities</b></td>
        <td>[]enum</td>
        <td>
          The severities. A request without `dpxlExpression` needs at least one, and a request with it must have none. A response with `dpxlExpression` has an empty list.<br/>
          <br/>
            <i>Enum</i>: debug, verbose, info, warning, error, critical<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindexsubsystems">subsystems</a></b></td>
        <td>object</td>
        <td>
          Rule.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindextargetsindex">targets</a></b></td>
        <td>[]object</td>
        <td>
          List of data targets/destinations to which this policy routes data. A log policy created without targets has one target: the `logs` dataset of the `default` dataspace, with the priority and the override of the policy. A span policy has one `spans` target. A RUM policy has none.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].applications
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindex)</sup></sup>



Rule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>names</b></td>
        <td>[]string</td>
        <td>
          The value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator. The service stores the values in lower case.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          Rule type id.<br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].archiveRetention
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindex)</sup></sup>



Archive retention.
It refers to a ArchiveRetention by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindexarchiveretentionbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          Reference to the retention policy<br/>
          <br/>
            <i>Validations</i>:<li>has(self.name) != has(self.id): exactly one of name or id must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].archiveRetention.backendRef
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindexarchiveretention)</sup></sup>



Reference to the retention policy

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID of the policy.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the policy.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].priorityOverride
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindex)</sup></sup>



Priority override.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindexpriorityoverridequotabased">quotaBased</a></b></td>
        <td>object</td>
        <td>
          Quota based.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].priorityOverride.quotaBased
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindexpriorityoverride)</sup></sup>



Quota based.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindexpriorityoverridequotabasedusagetiersindex">usageTiers</a></b></td>
        <td>[]object</td>
        <td>
          Ordered list of usage tiers that map daily quota consumption percentages to priority levels. Percentages must be strictly increasing and priorities strictly decreasing, using only LOW, MEDIUM, or HIGH.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].priorityOverride.quotaBased.usageTiers[index]
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindexpriorityoverridequotabased)</sup></sup>



TCOLogsPoliciesUsageTier is the UsageTier object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dailyQuotaPercentage</b></td>
        <td>int or string</td>
        <td>
          The daily quota percentage. Must be between 0 and 100.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: block, low, medium, high<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].subsystems
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindex)</sup></sup>



Rule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>names</b></td>
        <td>[]string</td>
        <td>
          The value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator. The service stores the values in lower case.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          Rule type id.<br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].targets[index]
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindex)</sup></sup>



TCOLogsPoliciesV1Target is the v1.Target object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dataset</b></td>
        <td>string</td>
        <td>
          The dataset.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The base priority for the target.<br/>
          <br/>
            <i>Enum</i>: block, low, medium, high<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindextargetsindexarchiveretention">archiveRetention</a></b></td>
        <td>object</td>
        <td>
          Optional archive retention configuration for the target. The service accepts it and does not store it: a target never returns it.
It refers to a ArchiveRetention by backend id, backend name, or custom resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>dataspace</b></td>
        <td>string</td>
        <td>
          The dataspace. Only `default` is supported, in any letter case; the service rejects another value with `400`. A log policy target reads back with the value as sent, and with `default` when it is omitted. Span and RUM policies reject targets in a request: a span policy reads back with one `spans` target in `default`, and a RUM policy with none.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindextargetsindexpriorityoverride">priorityOverride</a></b></td>
        <td>object</td>
        <td>
          Optional quota-based tiered priority override for the target.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].targets[index].archiveRetention
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindextargetsindex)</sup></sup>



Optional archive retention configuration for the target. The service accepts it and does not store it: a target never returns it.
It refers to a ArchiveRetention by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindextargetsindexarchiveretentionbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          Reference to the retention policy<br/>
          <br/>
            <i>Validations</i>:<li>has(self.name) != has(self.id): exactly one of name or id must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].targets[index].archiveRetention.backendRef
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindextargetsindexarchiveretention)</sup></sup>



Reference to the retention policy

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID of the policy.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the policy.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].targets[index].priorityOverride
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindextargetsindex)</sup></sup>



Optional quota-based tiered priority override for the target.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindextargetsindexpriorityoverridequotabased">quotaBased</a></b></td>
        <td>object</td>
        <td>
          Quota based.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].targets[index].priorityOverride.quotaBased
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindextargetsindexpriorityoverride)</sup></sup>



Quota based.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcologspoliciesspecpoliciesindextargetsindexpriorityoverridequotabasedusagetiersindex">usageTiers</a></b></td>
        <td>[]object</td>
        <td>
          Ordered list of usage tiers that map daily quota consumption percentages to priority levels. Percentages must be strictly increasing and priorities strictly decreasing, using only LOW, MEDIUM, or HIGH.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.spec.policies[index].targets[index].priorityOverride.quotaBased.usageTiers[index]
<sup><sup>[↩ Parent](#tcologspoliciesspecpoliciesindextargetsindexpriorityoverridequotabased)</sup></sup>



TCOLogsPoliciesUsageTier is the UsageTier object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dailyQuotaPercentage</b></td>
        <td>int or string</td>
        <td>
          The daily quota percentage. Must be between 0 and 100.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: block, low, medium, high<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.status
<sup><sup>[↩ Parent](#tcologspolicies)</sup></sup>



TCOLogsPoliciesStatus defines the observed state of a TCOLogsPolicies.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcologspoliciesstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOLogsPolicies.status.conditions[index]
<sup><sup>[↩ Parent](#tcologspoliciesstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## TCORumPolicies
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






TCORumPolicies is the Schema for the tcorumpolicies API.
NOTE: The TCORumPolicies is the whole list of the API. Each write replaces every item of the list,
so an item that the spec does not have is removed. Deleting the TCORumPolicies removes every item.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>TCORumPolicies</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#tcorumpoliciesspec">spec</a></b></td>
        <td>object</td>
        <td>
          TCORumPoliciesSpec defines the desired state of a TCORumPolicies.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcorumpoliciesstatus">status</a></b></td>
        <td>object</td>
        <td>
          TCORumPoliciesStatus defines the observed state of a TCORumPolicies.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec
<sup><sup>[↩ Parent](#tcorumpolicies)</sup></sup>



TCORumPoliciesSpec defines the desired state of a TCORumPolicies.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcorumpoliciesspecpoliciesindex">policies</a></b></td>
        <td>[]object</td>
        <td>
          List of policies.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec.policies[index]
<sup><sup>[↩ Parent](#tcorumpoliciesspec)</sup></sup>



TCORumPoliciesPolicy is the Policy object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable name for the policy. Only Latin-1 characters are accepted.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          TCO priority level assigned to a policy, controlling how data is routed and archived.<br/>
          <br/>
            <i>Enum</i>: block, low, medium, high<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#tcorumpoliciesspecpoliciesindexapplications">applications</a></b></td>
        <td>object</td>
        <td>
          Rule.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcorumpoliciesspecpoliciesindexarchiveretention">archiveRetention</a></b></td>
        <td>object</td>
        <td>
          Archive retention.
It refers to a ArchiveRetention by backend id, backend name, or custom resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Optional free-text description of the policy's purpose. Only Latin-1 characters are accepted. A policy that `POST /dataplans/policies/v1` created without a description returns an empty string. A policy that an atomic overwrite created without a description can return none.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>disabled</b></td>
        <td>boolean</td>
        <td>
          Indicates whether the policy is actively evaluated and applied. A create or atomic-overwrite request sets it as the opposite of its `disabled` value; `PUT /dataplans/policies/v1` sets `enabled` directly.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>dpxlExpression</b></td>
        <td>string</td>
        <td>
          The DataPrime expression that selects the data. It starts with a version tag, for example `<v1> $d.severity == 'INFO'`; the service rejects an expression without one.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcorumpoliciesspecpoliciesindexpriorityoverride">priorityOverride</a></b></td>
        <td>object</td>
        <td>
          Priority override.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severities</b></td>
        <td>[]enum</td>
        <td>
          The severities. A request without `dpxlExpression` needs at least one, and a request with it must have none. A response with `dpxlExpression` has an empty list.<br/>
          <br/>
            <i>Enum</i>: debug, verbose, info, warning, error, critical<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcorumpoliciesspecpoliciesindexsubsystems">subsystems</a></b></td>
        <td>object</td>
        <td>
          Rule.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec.policies[index].applications
<sup><sup>[↩ Parent](#tcorumpoliciesspecpoliciesindex)</sup></sup>



Rule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>names</b></td>
        <td>[]string</td>
        <td>
          The value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator. The service stores the values in lower case.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          Rule type id.<br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec.policies[index].archiveRetention
<sup><sup>[↩ Parent](#tcorumpoliciesspecpoliciesindex)</sup></sup>



Archive retention.
It refers to a ArchiveRetention by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcorumpoliciesspecpoliciesindexarchiveretentionbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          Reference to the retention policy<br/>
          <br/>
            <i>Validations</i>:<li>has(self.name) != has(self.id): exactly one of name or id must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec.policies[index].archiveRetention.backendRef
<sup><sup>[↩ Parent](#tcorumpoliciesspecpoliciesindexarchiveretention)</sup></sup>



Reference to the retention policy

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID of the policy.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the policy.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec.policies[index].priorityOverride
<sup><sup>[↩ Parent](#tcorumpoliciesspecpoliciesindex)</sup></sup>



Priority override.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcorumpoliciesspecpoliciesindexpriorityoverridequotabased">quotaBased</a></b></td>
        <td>object</td>
        <td>
          Quota based.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec.policies[index].priorityOverride.quotaBased
<sup><sup>[↩ Parent](#tcorumpoliciesspecpoliciesindexpriorityoverride)</sup></sup>



Quota based.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcorumpoliciesspecpoliciesindexpriorityoverridequotabasedusagetiersindex">usageTiers</a></b></td>
        <td>[]object</td>
        <td>
          Ordered list of usage tiers that map daily quota consumption percentages to priority levels. Percentages must be strictly increasing and priorities strictly decreasing, using only LOW, MEDIUM, or HIGH.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec.policies[index].priorityOverride.quotaBased.usageTiers[index]
<sup><sup>[↩ Parent](#tcorumpoliciesspecpoliciesindexpriorityoverridequotabased)</sup></sup>



TCORumPoliciesUsageTier is the UsageTier object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dailyQuotaPercentage</b></td>
        <td>int or string</td>
        <td>
          The daily quota percentage. Must be between 0 and 100.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: block, low, medium, high<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCORumPolicies.spec.policies[index].subsystems
<sup><sup>[↩ Parent](#tcorumpoliciesspecpoliciesindex)</sup></sup>



Rule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>names</b></td>
        <td>[]string</td>
        <td>
          The value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator. The service stores the values in lower case.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          Rule type id.<br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCORumPolicies.status
<sup><sup>[↩ Parent](#tcorumpolicies)</sup></sup>



TCORumPoliciesStatus defines the observed state of a TCORumPolicies.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcorumpoliciesstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCORumPolicies.status.conditions[index]
<sup><sup>[↩ Parent](#tcorumpoliciesstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## TCOTracesPolicies
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






TCOTracesPolicies is the Schema for the tcotracespolicies API.
NOTE: The TCOTracesPolicies is the whole list of the API. Each write replaces every item of the list,
so an item that the spec does not have is removed. Deleting the TCOTracesPolicies removes every item.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>TCOTracesPolicies</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesspec">spec</a></b></td>
        <td>object</td>
        <td>
          TCOTracesPoliciesSpec defines the desired state of a TCOTracesPolicies.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesstatus">status</a></b></td>
        <td>object</td>
        <td>
          TCOTracesPoliciesStatus defines the observed state of a TCOTracesPolicies.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec
<sup><sup>[↩ Parent](#tcotracespolicies)</sup></sup>



TCOTracesPoliciesSpec defines the desired state of a TCOTracesPolicies.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindex">policies</a></b></td>
        <td>[]object</td>
        <td>
          List of policies.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index]
<sup><sup>[↩ Parent](#tcotracespoliciesspec)</sup></sup>



TCOTracesPoliciesPolicy is the Policy object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable name for the policy. Only Latin-1 characters are accepted.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          TCO priority level assigned to a policy, controlling how data is routed and archived.<br/>
          <br/>
            <i>Enum</i>: block, low, medium, high<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexactions">actions</a></b></td>
        <td>object</td>
        <td>
          Rule.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexapplications">applications</a></b></td>
        <td>object</td>
        <td>
          Rule.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexarchiveretention">archiveRetention</a></b></td>
        <td>object</td>
        <td>
          Archive retention.
It refers to a ArchiveRetention by backend id, backend name, or custom resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Optional free-text description of the policy's purpose. Only Latin-1 characters are accepted. A policy that `POST /dataplans/policies/v1` created without a description returns an empty string. A policy that an atomic overwrite created without a description can return none.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>disabled</b></td>
        <td>boolean</td>
        <td>
          Indicates whether the policy is actively evaluated and applied. A create or atomic-overwrite request sets it as the opposite of its `disabled` value; `PUT /dataplans/policies/v1` sets `enabled` directly.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>dpxlExpression</b></td>
        <td>string</td>
        <td>
          The DataPrime expression that selects the spans. It starts with a version tag, for example `<v1> $l.serviceName == 'checkout'`. The service rejects it next to an application, subsystem, service, action, or tag rule.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexpriorityoverride">priorityOverride</a></b></td>
        <td>object</td>
        <td>
          Priority override.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexservices">services</a></b></td>
        <td>object</td>
        <td>
          Rule.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexsubsystems">subsystems</a></b></td>
        <td>object</td>
        <td>
          Rule.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindextagsindex">tags</a></b></td>
        <td>[]object</td>
        <td>
          The tag rules. The service does not keep their order.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].actions
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindex)</sup></sup>



Rule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>names</b></td>
        <td>[]string</td>
        <td>
          The value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator. The service stores the values in lower case.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          Rule type id.<br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].applications
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindex)</sup></sup>



Rule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>names</b></td>
        <td>[]string</td>
        <td>
          The value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator. The service stores the values in lower case.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          Rule type id.<br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].archiveRetention
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindex)</sup></sup>



Archive retention.
It refers to a ArchiveRetention by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexarchiveretentionbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          Reference to the retention policy<br/>
          <br/>
            <i>Validations</i>:<li>has(self.name) != has(self.id): exactly one of name or id must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].archiveRetention.backendRef
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindexarchiveretention)</sup></sup>



Reference to the retention policy

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          ID of the policy.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the policy.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].priorityOverride
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindex)</sup></sup>



Priority override.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexpriorityoverridequotabased">quotaBased</a></b></td>
        <td>object</td>
        <td>
          Quota based.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].priorityOverride.quotaBased
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindexpriorityoverride)</sup></sup>



Quota based.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcotracespoliciesspecpoliciesindexpriorityoverridequotabasedusagetiersindex">usageTiers</a></b></td>
        <td>[]object</td>
        <td>
          Ordered list of usage tiers that map daily quota consumption percentages to priority levels. Percentages must be strictly increasing and priorities strictly decreasing, using only LOW, MEDIUM, or HIGH.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].priorityOverride.quotaBased.usageTiers[index]
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindexpriorityoverridequotabased)</sup></sup>



TCOTracesPoliciesUsageTier is the UsageTier object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dailyQuotaPercentage</b></td>
        <td>int or string</td>
        <td>
          The daily quota percentage. Must be between 0 and 100.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: block, low, medium, high<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].services
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindex)</sup></sup>



Rule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>names</b></td>
        <td>[]string</td>
        <td>
          The value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator. The service stores the values in lower case.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          Rule type id.<br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].subsystems
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindex)</sup></sup>



Rule.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>names</b></td>
        <td>[]string</td>
        <td>
          The value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator. The service stores the values in lower case.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          Rule type id.<br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.spec.policies[index].tags[index]
<sup><sup>[↩ Parent](#tcotracespoliciesspecpoliciesindex)</sup></sup>



TCOTracesPoliciesTagRule is the TagRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          The tag name. Must start with "tags.".<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>ruleType</b></td>
        <td>enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: is, is_not, start_with, includes<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The tag value(s) to match. For IS and IS_NOT rules, up to 50 comma-separated values. For START_WITH and INCLUDES rules, a single value: a comma is part of the value, not a separator.
The API holds the values as one string, joined by ",".<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.status
<sup><sup>[↩ Parent](#tcotracespolicies)</sup></sup>



TCOTracesPoliciesStatus defines the observed state of a TCOTracesPolicies.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#tcotracespoliciesstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### TCOTracesPolicies.status.conditions[index]
<sup><sup>[↩ Parent](#tcotracespoliciesstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Team
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






Team is the Schema for the teams API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Team</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#teamspec">spec</a></b></td>
        <td>object</td>
        <td>
          TeamSpec defines the desired state of a Team.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#teamstatus">status</a></b></td>
        <td>object</td>
        <td>
          TeamStatus defines the observed state of a Team.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Team.spec
<sup><sup>[↩ Parent](#team)</sup></sup>



TeamSpec defines the desired state of a Team.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dailyQuota</b></td>
        <td>int or string</td>
        <td>
          Daily quota assigned to the team, in quota units per day. The service stores the quota as a 32-bit float, so the value reads back as the nearest 32-bit float: 0.3 reads back as 0.30000001192092896.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>teamName</b></td>
        <td>string</td>
        <td>
          Display name of the team. Unique in the organization; never empty.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Team.status
<sup><sup>[↩ Parent](#team)</sup></sup>



TeamStatus defines the observed state of a Team.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#teamstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Team.status.conditions[index]
<sup><sup>[↩ Parent](#teamstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## ViewFolder
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






ViewFolder is the Schema for the viewfolders API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>ViewFolder</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#viewfolderspec">spec</a></b></td>
        <td>object</td>
        <td>
          ViewFolderSpec defines the desired state of a ViewFolder.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#viewfolderstatus">status</a></b></td>
        <td>object</td>
        <td>
          ViewFolderStatus defines the observed state of a ViewFolder.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ViewFolder.spec
<sup><sup>[↩ Parent](#viewfolder)</sup></sup>



ViewFolderSpec defines the desired state of a ViewFolder.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Folder name<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### ViewFolder.status
<sup><sup>[↩ Parent](#viewfolder)</sup></sup>



ViewFolderStatus defines the observed state of a ViewFolder.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#viewfolderstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### ViewFolder.status.conditions[index]
<sup><sup>[↩ Parent](#viewfolderstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## View
<sup><sup>[↩ Parent](#coralogixcomv1alpha1 )</sup></sup>






View is the Schema for the views API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1alpha1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>View</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#viewspec">spec</a></b></td>
        <td>object</td>
        <td>
          ViewSpec defines the desired state of a View.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#viewstatus">status</a></b></td>
        <td>object</td>
        <td>
          ViewStatus defines the observed state of a View.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### View.spec
<sup><sup>[↩ Parent](#view)</sup></sup>



ViewSpec defines the desired state of a View.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#viewspecfilters">filters</a></b></td>
        <td>object</td>
        <td>
          Selected filters.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          View name<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#viewspectimeselection">timeSelection</a></b></td>
        <td>object</td>
        <td>
          Time selection.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.customSelection) ? 1 : 0) + (has(self.quickSelection) ? 1 : 0) == 1: Exactly one of customSelection, quickSelection must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#viewspecfolder">folder</a></b></td>
        <td>object</td>
        <td>
          Unique identifier for folders
It refers to a ViewFolder custom resource through resourceRef.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#viewspecsearchquery">searchQuery</a></b></td>
        <td>object</td>
        <td>
          Search query.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>viewType</b></td>
        <td>enum</td>
        <td>
          View type.<br/>
          <br/>
            <i>Enum</i>: logs, templates, archiveLogs, archiveTemplates<br/>
            <i>Default</i>: logs<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### View.spec.filters
<sup><sup>[↩ Parent](#viewspec)</sup></sup>



Selected filters.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#viewspecfiltersfiltersindex">filters</a></b></td>
        <td>[]object</td>
        <td>
          List of filters.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### View.spec.filters.filters[index]
<sup><sup>[↩ Parent](#viewspecfilters)</sup></sup>



ViewsV1Filter is the views.v1.Filter object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Filter name<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>selectedValues</b></td>
        <td>map[string]boolean</td>
        <td>
          Filter values to select, each set to true. The service keeps only the values set to true and drops a value set to false.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### View.spec.timeSelection
<sup><sup>[↩ Parent](#viewspec)</sup></sup>



Time selection.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#viewspectimeselectioncustomselection">customSelection</a></b></td>
        <td>object</td>
        <td>
          Custom time selection.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#viewspectimeselectionquickselection">quickSelection</a></b></td>
        <td>object</td>
        <td>
          Quick time selection.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### View.spec.timeSelection.customSelection
<sup><sup>[↩ Parent](#viewspectimeselection)</sup></sup>



Custom time selection.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fromTime</b></td>
        <td>string</td>
        <td>
          The from time.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>toTime</b></td>
        <td>string</td>
        <td>
          The to time.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### View.spec.timeSelection.quickSelection
<sup><sup>[↩ Parent](#viewspectimeselection)</sup></sup>



Quick time selection.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>seconds</b></td>
        <td>integer</td>
        <td>
          Length of the quick time range, in seconds. The service stores the nearest of 60, 120, 300, 900, 1800, 3600, 7200, 21600, 43200, 86400, 172800, 259200, 432000, and 604800.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### View.spec.folder
<sup><sup>[↩ Parent](#viewspec)</sup></sup>



Unique identifier for folders
It refers to a ViewFolder custom resource through resourceRef.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#viewspecfolderresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### View.spec.folder.resourceRef
<sup><sup>[↩ Parent](#viewspecfolder)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### View.spec.searchQuery
<sup><sup>[↩ Parent](#viewspec)</sup></sup>



Search query.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          Query string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>syntaxType</b></td>
        <td>enum</td>
        <td>
          Syntax type.<br/>
          <br/>
            <i>Enum</i>: lucene, dataprime<br/>
            <i>Default</i>: lucene<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### View.status
<sup><sup>[↩ Parent](#view)</sup></sup>



ViewStatus defines the observed state of a View.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#viewstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### View.status.conditions[index]
<sup><sup>[↩ Parent](#viewstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

# coralogix.com/v1beta1

Resource Types:

- [Alert](#alert)




## Alert
<sup><sup>[↩ Parent](#coralogixcomv1beta1 )</sup></sup>






Alert is the Schema for the alerts API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>coralogix.com/v1beta1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Alert</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspec">spec</a></b></td>
        <td>object</td>
        <td>
          AlertSpec defines the desired state of a Alert.<br/>
          <br/>
            <i>Validations</i>:<li>!has(self.alertType.logsImmediate) || !has(self.groupByKeys): groupByKeys is not supported for this alert type</li><li>!(self.phantomMode && has(self.notificationGroup)): Phantom alerts must not have a notification group set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertstatus">status</a></b></td>
        <td>object</td>
        <td>
          AlertStatus defines the observed state of a Alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec
<sup><sup>[↩ Parent](#alert)</sup></sup>



AlertSpec defines the desired state of a Alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttype">alertType</a></b></td>
        <td>object</td>
        <td>
          AlertSpecAlertType holds the alertType fields of the released CR.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.logsImmediate) ? 1 : 0) + (has(self.tracingImmediate) ? 1 : 0) + (has(self.logsThreshold) ? 1 : 0) + (has(self.logsRatioThreshold) ? 1 : 0) + (has(self.logsTimeRelativeThreshold) ? 1 : 0) + (has(self.metricThreshold) ? 1 : 0) + (has(self.tracingThreshold) ? 1 : 0) + (has(self.flow) ? 1 : 0) + (has(self.logsAnomaly) ? 1 : 0) + (has(self.metricAnomaly) ? 1 : 0) + (has(self.logsNewValue) ? 1 : 0) + (has(self.logsUniqueCount) ? 1 : 0) + (has(self.sloThreshold) ? 1 : 0) + (has(self.analyticsResultCount) ? 1 : 0) + (has(self.analyticsThreshold) ? 1 : 0) <= 1: At most one of logsImmediate, tracingImmediate, logsThreshold, logsRatioThreshold, logsTimeRelativeThreshold, metricThreshold, tracingThreshold, flow, logsAnomaly, metricAnomaly, logsNewValue, logsUniqueCount, sloThreshold, analyticsResultCount, analyticsThreshold can be set</li><li>(has(self.logsImmediate) ? 1 : 0) + (has(self.logsThreshold) ? 1 : 0) + (has(self.logsRatioThreshold) ? 1 : 0) + (has(self.logsTimeRelativeThreshold) ? 1 : 0) + (has(self.metricThreshold) ? 1 : 0) + (has(self.tracingThreshold) ? 1 : 0) + (has(self.tracingImmediate) ? 1 : 0) + (has(self.flow) ? 1 : 0) + (has(self.logsAnomaly) ? 1 : 0) + (has(self.metricAnomaly) ? 1 : 0) + (has(self.logsNewValue) ? 1 : 0) + (has(self.logsUniqueCount) ? 1 : 0) + (has(self.sloThreshold) ? 1 : 0) + (has(self.analyticsResultCount) ? 1 : 0) + (has(self.analyticsThreshold) ? 1 : 0) == 1: Exactly one of logsImmediate, logsThreshold, logsRatioThreshold, logsTimeRelativeThreshold, metricThreshold, tracingThreshold, tracingImmediate, flow, logsAnomaly, metricAnomaly, logsNewValue, logsUniqueCount, sloThreshold, analyticsResultCount, analyticsThreshold must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          The name of the alert definition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority level of the alert<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
            <i>Default</i>: p5<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>accessPolicy</b></td>
        <td>string</td>
        <td>
          JSON string representing the access policy for this alert. When omitted, the policy is not managed and is left unchanged. Set to "" to keep the alert without a policy.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettings">caseSettings</a></b></td>
        <td>object</td>
        <td>
          Settings controlling how the alert interacts with cases. When omitted on create, defaults apply (case auto-resolve enabled, no enrichment queries, no case destinations). Replace is a full overwrite: omitting this field on replace resets any previously configured case settings to those defaults. In read responses, this field is absent when no case settings were configured, meaning those same defaults are in effect.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecdatasourcesindex">dataSources</a></b></td>
        <td>[]object</td>
        <td>
          The sources from which to sample logs<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          A detailed description of what the alert monitors and when it triggers<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Whether the alert is currently active and monitoring<br/>
          <br/>
            <i>Default</i>: true<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>entityLabels</b></td>
        <td>map[string]string</td>
        <td>
          Labels used to identify and categorize the alert entity<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupByKeys</b></td>
        <td>[]string</td>
        <td>
          Keys used to group and aggregate alert data<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecincidentssettings">incidentsSettings</a></b></td>
        <td>object</td>
        <td>
          Incident creation and management settings<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroup">notificationGroup</a></b></td>
        <td>object</td>
        <td>
          Primary notification group for alert events<br/>
          <br/>
            <i>Validations</i>:<li>!(has(self.destinations) && has(self.router)): At most one of Destinations or Router can be set.</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindex">notificationGroupExcess</a></b></td>
        <td>[]object</td>
        <td>
          Additional notification groups for alerts (deprecated)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>phantomMode</b></td>
        <td>boolean</td>
        <td>
          Whether the alert is in phantom mode (creating incidents or not)<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecschedule">schedule</a></b></td>
        <td>object</td>
        <td>
          Alert activity schedule. Will be activated all the time if not specified.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType
<sup><sup>[↩ Parent](#alertspec)</sup></sup>



AlertSpecAlertType holds the alertType fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeanalyticsresultcount">analyticsResultCount</a></b></td>
        <td>object</td>
        <td>
          Configuration for analytics result count alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeanalyticsthreshold">analyticsThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for analytics threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeflow">flow</a></b></td>
        <td>object</td>
        <td>
          Configuration for flow-based alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsanomaly">logsAnomaly</a></b></td>
        <td>object</td>
        <td>
          Configuration for log-based anomaly detection alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsimmediate">logsImmediate</a></b></td>
        <td>object</td>
        <td>
          Configuration for immediate log-based alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsnewvalue">logsNewValue</a></b></td>
        <td>object</td>
        <td>
          Configuration for alerts triggered by new log values<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsratiothreshold">logsRatioThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for log-based ratio threshold alerts<br/>
          <br/>
            <i>Validations</i>:<li>!has(self.undetectedValuesManagement) || self.rules.exists(r, r.condition.conditionType == 'lessThan'): undetectedValuesManagement requires at least one rule with a lessThan condition</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsthreshold">logsThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for log-based threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethreshold">logsTimeRelativeThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for time-relative log threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecount">logsUniqueCount</a></b></td>
        <td>object</td>
        <td>
          Configuration for alerts based on unique log value counts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricanomaly">metricAnomaly</a></b></td>
        <td>object</td>
        <td>
          Configuration for metric-based anomaly detection alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricthreshold">metricThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for metric-based threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeslothreshold">sloThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for SLO-based alerts<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.errorBudget) ? 1 : 0) + (has(self.burnRate) ? 1 : 0) == 1: Exactly one of errorBudget, burnRate must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingimmediate">tracingImmediate</a></b></td>
        <td>object</td>
        <td>
          Configuration for immediate tracing-based alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingthreshold">tracingThreshold</a></b></td>
        <td>object</td>
        <td>
          Configuration for tracing-based threshold alerts<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsResultCount
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for analytics result count alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeanalyticsresultcountdataprimequery">dataprimeQuery</a></b></td>
        <td>object</td>
        <td>
          The DataPrime query to evaluate<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeframeMinutes</b></td>
        <td>integer</td>
        <td>
          The evaluation window duration in minutes<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 1<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 0<br/>
            <i>Maximum</i>: 1.08e+07<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>evaluationPeriodMinutes</b></td>
        <td>integer</td>
        <td>
          How often the alert is evaluated, in minutes. Optional: when omitted on create or replace, the value is min(10, timeframeMinutes). May exceed timeframeMinutes, in which case data between evaluations is not covered by any evaluation.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeanalyticsresultcountnodatapolicy">noDataPolicy</a></b></td>
        <td>object</td>
        <td>
          Configuration for how to treat and what state to give to an alert with no data<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          The comparison operator applied to the row count of every rule. With grouping, rows are counted per group.<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan, moreThanOrEquals, lessThanOrEquals, equals, notEquals<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeanalyticsresultcountrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The per-priority trigger rules. Each rule compares the number of result rows meeting its condition to its count threshold. When several rules hold for the same result, the highest priority wins. When omitted or empty, the alert has one rule at its own priority with a count threshold of 0.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsResultCount.dataprimeQuery
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsresultcount)</sup></sup>



The DataPrime query to evaluate

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          The DataPrime query string<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsResultCount.noDataPolicy
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsresultcount)</sup></sup>



Configuration for how to treat and what state to give to an alert with no data

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          The state to which the alert falls back to when theres no data (replaces UndetectedValuesManagement - this feature is being released gradually and might not be available for all customers yet)<br/>
          <br/>
            <i>Enum</i>: ok, alerting, keepLast, noData<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRetireSeconds</b></td>
        <td>integer</td>
        <td>
          The timeframe in seconds for auto retiring values that were detected as no-data. accepts only multiples of 60 seconds<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsResultCount.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsresultcount)</sup></sup>



AlertAnalyticsResultCountRule is the AnalyticsResultCountRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeanalyticsresultcountrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          Which result rows the rule counts and the count it is compared against. When omitted, every result row counts and the count threshold is 0.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeanalyticsresultcountrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The priority the alert triggers at when the rule holds. A rule that sets no priority triggers at P5, the lowest.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsResultCount.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsresultcountrulesindex)</sup></sup>



Which result rows the rule counts and the count it is compared against. When omitted, every result row counts and the count threshold is 0.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>countThreshold</b></td>
        <td>integer</td>
        <td>
          The number of result rows meeting the rule that the alert's operator compares against. With the default operator the rule triggers when more rows than this meet it. When omitted, 0.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>expression</b></td>
        <td>string</td>
        <td>
          A DataPrime boolean expression over the columns of the query result. Only rows it holds for are counted. When omitted or empty, every result row counts.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsResultCount.rules[index].override
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsresultcountrulesindex)</sup></sup>



The priority the alert triggers at when the rule holds. A rule that sets no priority triggers at P5, the lowest.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsThreshold
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for analytics threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeanalyticsthresholddataprimequery">dataprimeQuery</a></b></td>
        <td>object</td>
        <td>
          The DataPrime query to evaluate<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeanalyticsthresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The per-priority threshold rules<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeframeMinutes</b></td>
        <td>integer</td>
        <td>
          The evaluation window duration in minutes<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 1<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Minimum</i>: 0<br/>
            <i>Maximum</i>: 1.08e+07<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>evaluationPeriodMinutes</b></td>
        <td>integer</td>
        <td>
          How often the alert is evaluated, in minutes. Optional: when omitted on create or replace, the value is min(10, timeframeMinutes). May exceed timeframeMinutes, in which case data between evaluations is not covered by any evaluation.<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeanalyticsthresholdnodatapolicy">noDataPolicy</a></b></td>
        <td>object</td>
        <td>
          Configuration for how to treat and what state to give to an alert with no data<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>operator</b></td>
        <td>enum</td>
        <td>
          The comparison operator applied to all threshold rules<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan, moreThanOrEquals, lessThanOrEquals, equals, notEquals<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>targetColumn</b></td>
        <td>string</td>
        <td>
          The name of the numeric result column to compare<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>useRowsAsPermutations</b></td>
        <td>boolean</td>
        <td>
          Deprecated: the service derives this value from the DataPrime query. Whether each result row is treated as a separate permutation. When omitted, it is true when the query has group-by keys (for example `groupby`) and false otherwise. A sent value that disagrees with the query is rejected.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsThreshold.dataprimeQuery
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsthreshold)</sup></sup>



The DataPrime query to evaluate

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          The DataPrime query string<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsThreshold.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsthreshold)</sup></sup>



AlertAnalyticsThresholdRule is the AnalyticsThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeanalyticsthresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the threshold rule<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeanalyticsthresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsthresholdrulesindex)</sup></sup>



The condition for the threshold rule

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value to compare against<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsthresholdrulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.analyticsThreshold.noDataPolicy
<sup><sup>[↩ Parent](#alertspecalerttypeanalyticsthreshold)</sup></sup>



Configuration for how to treat and what state to give to an alert with no data

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          The state to which the alert falls back to when theres no data (replaces UndetectedValuesManagement - this feature is being released gradually and might not be available for all customers yet)<br/>
          <br/>
            <i>Enum</i>: ok, alerting, keepLast, noData<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRetireSeconds</b></td>
        <td>integer</td>
        <td>
          The timeframe in seconds for auto retiring values that were detected as no-data. accepts only multiples of 60 seconds<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.flow
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for flow-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enforceSuppression</b></td>
        <td>boolean</td>
        <td>
          The enforce suppression.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeflowstagesindex">stages</a></b></td>
        <td>[]object</td>
        <td>
          The stages of the flow alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.flow.stages[index]
<sup><sup>[↩ Parent](#alertspecalerttypeflow)</sup></sup>



AlertFlowStages is the FlowStages object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeflowstagesindexflowstagestype">flowStagesType</a></b></td>
        <td>object</td>
        <td>
          The flow stages groups.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeframeMs</b></td>
        <td>integer</td>
        <td>
          The timeframe ms.<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>timeframeType</b></td>
        <td>enum</td>
        <td>
          The type of timeframe for the flow alert.<br/>
          <br/>
            <i>Enum</i>: unspecified, upTo<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.flow.stages[index].flowStagesType
<sup><sup>[↩ Parent](#alertspecalerttypeflowstagesindex)</sup></sup>



The flow stages groups.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeflowstagesindexflowstagestypegroupsindex">groups</a></b></td>
        <td>[]object</td>
        <td>
          List of groups.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.flow.stages[index].flowStagesType.groups[index]
<sup><sup>[↩ Parent](#alertspecalerttypeflowstagesindexflowstagestype)</sup></sup>



AlertFlowStagesGroup is the FlowStagesGroup object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindex">alertDefs</a></b></td>
        <td>[]object</td>
        <td>
          The alert definitions for the flow stage group.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>alertsOp</b></td>
        <td>enum</td>
        <td>
          The logical operation to apply to the alerts in the group.<br/>
          <br/>
            <i>Enum</i>: and, or<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>nextOp</b></td>
        <td>enum</td>
        <td>
          The logical operation to apply to the next stage.<br/>
          <br/>
            <i>Enum</i>: and, or<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.flow.stages[index].flowStagesType.groups[index].alertDefs[index]
<sup><sup>[↩ Parent](#alertspecalerttypeflowstagesindexflowstagestypegroupsindex)</sup></sup>



AlertFlowStagesGroupsAlertDefs is the FlowStagesGroupsAlertDefs object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertref">alertRef</a></b></td>
        <td>object</td>
        <td>
          The alert definition ID
It refers to a Alert by backend id, backend name, or custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>not</b></td>
        <td>boolean</td>
        <td>
          Whether to negate the alert definition or not.<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.flow.stages[index].flowStagesType.groups[index].alertDefs[index].alertRef
<sup><sup>[↩ Parent](#alertspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindex)</sup></sup>



The alert definition ID
It refers to a Alert by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertrefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) != has(self.name): One of id or name is required</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertrefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.flow.stages[index].flowStagesType.groups[index].alertDefs[index].alertRef.backendRef
<sup><sup>[↩ Parent](#alertspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.flow.stages[index].flowStagesType.groups[index].alertDefs[index].alertRef.resourceRef
<sup><sup>[↩ Parent](#alertspecalerttypeflowstagesindexflowstagestypegroupsindexalertdefsindexalertref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for log-based anomaly detection alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsanomalyrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the log anomaly alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsanomalyanomalyalertsettings">anomalyAlertSettings</a></b></td>
        <td>object</td>
        <td>
          Anomaly alert settings configuration<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsanomalylogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          Filter configuration for log-based alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The filter to specify which fields to include in the notification payload<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomaly)</sup></sup>



AlertLogsAnomalyRule is the LogsAnomalyRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsanomalyrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the threshold alert<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomalyrulesindex)</sup></sup>



The condition for the threshold alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minimumThreshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
          <br/>
            <i>Default</i>: 0<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsanomalyrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThanUsual<br/>
            <i>Default</i>: moreThanUsual<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomalyrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.anomalyAlertSettings
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomaly)</sup></sup>



Anomaly alert settings configuration

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>percentageOfDeviation</b></td>
        <td>int or string</td>
        <td>
          The percentage of deviation from the baseline for triggering the alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.logsFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomaly)</sup></sup>



Filter configuration for log-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsanomalylogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomalylogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsanomalylogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomalylogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsanomalylogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsanomalylogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomalylogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsAnomaly.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsanomalylogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsImmediate
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for immediate log-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsimmediatelogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for immediate alerts.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The notification payload filter.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsImmediate.logsFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsimmediate)</sup></sup>



The filter to match log entries for immediate alerts.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsimmediatelogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsImmediate.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsimmediatelogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsimmediatelogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsImmediate.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertspecalerttypelogsimmediatelogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsimmediatelogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsimmediatelogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsImmediate.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsimmediatelogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsImmediate.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsimmediatelogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for alerts triggered by new log values

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsnewvaluelogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsnewvaluerulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the log new value alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The filter to specify which fields to include in the notification payload.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue.logsFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsnewvalue)</sup></sup>



The filter to match log entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsnewvaluelogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsnewvaluelogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertspecalerttypelogsnewvaluelogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsnewvaluelogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsnewvalue)</sup></sup>



AlertLogsNewValueRule is the LogsNewValueRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsnewvaluerulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for detecting new values in logs.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypelogsnewvaluerulesindex)</sup></sup>



The condition for detecting new values in logs.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>keypathToTrack</b></td>
        <td>string</td>
        <td>
          The keypath to track for new values<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsnewvaluerulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for detecting new values<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsNewValue.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertspecalerttypelogsnewvaluerulesindexcondition)</sup></sup>



The time window for detecting new values

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 12h, 24h, 48h, 72h, 1w, 1mo, 2mo, 3mo<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for log-based ratio threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholddenominator">denominator</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the denominator of the ratio<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>denominatorAlias</b></td>
        <td>string</td>
        <td>
          The alias for the denominator filter, used for display purposes<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdnumerator">numerator</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the numerator of the ratio<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>numeratorAlias</b></td>
        <td>string</td>
        <td>
          The alias for the numerator filter, used for display purposes<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the ratio alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupByFor</b></td>
        <td>enum</td>
        <td>
          The group by settings for the numerator and denominator filters<br/>
          <br/>
            <i>Enum</i>: both, numeratorOnly, denominatorOnly<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ignoreInfinity</b></td>
        <td>boolean</td>
        <td>
          The configuration for ignoring infinity values in the ratio<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The notification payload filter.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdundetectedvaluesmanagement">undetectedValuesManagement</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling the undetected values in the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.denominator
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothreshold)</sup></sup>



The filter to match log entries for the denominator of the ratio

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholddenominatorsimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.denominator.simpleFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholddenominator)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholddenominatorsimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.denominator.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholddenominatorsimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholddenominatorsimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholddenominatorsimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.denominator.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholddenominatorsimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.denominator.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholddenominatorsimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.numerator
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothreshold)</sup></sup>



The filter to match log entries for the numerator of the ratio

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdnumeratorsimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.numerator.simpleFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholdnumerator)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.numerator.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholdnumeratorsimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.numerator.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.numerator.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholdnumeratorsimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothreshold)</sup></sup>



AlertLogsRatioRules is the LogsRatioRules object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the ratio alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholdrulesindex)</sup></sup>



The condition for the ratio alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsratiothresholdrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholdrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          Specifies the time window for the ratio alert<br/>
          <br/>
            <i>Enum</i>: 5m, 10m, 15m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothresholdrulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsRatioThreshold.undetectedValuesManagement
<sup><sup>[↩ Parent](#alertspecalerttypelogsratiothreshold)</sup></sup>



Configuration for handling the undetected values in the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoRetireTimeframe</b></td>
        <td>enum</td>
        <td>
          The timeframe for auto-retiring the alert when undetected values are detected<br/>
          <br/>
            <i>Enum</i>: never, 5m, 10m, 1h, 2h, 6h, 12h, 24h<br/>
            <i>Default</i>: never<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>triggerUndetectedValues</b></td>
        <td>boolean</td>
        <td>
          Should trigger the alert when undetected values are detected<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for log-based threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the threshold alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdlogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for threshold alerts<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdnodatapolicy">noDataPolicy</a></b></td>
        <td>object</td>
        <td>
          User configuration to decide how to treat and what state to give to an alert with no data. Applies only when the alert's alertDefProperties.groupByKeys contains at least one key: an alert without group-by keys evaluates a time window with no matching logs as a count of 0 against its threshold, whatever this policy says.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The filter to specify which fields to include in the notification payload<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdundetectedvaluesmanagement">undetectedValuesManagement</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling the undetected values in the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsthreshold)</sup></sup>



AlertLogsThresholdRule is the LogsThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the threshold alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypelogsthresholdrulesindex)</sup></sup>



The condition for the threshold alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>logsThresholdConditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan, equals, notEquals<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertspecalerttypelogsthresholdrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertspecalerttypelogsthresholdrulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.logsFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsthreshold)</sup></sup>



The filter to match log entries for threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdlogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsthresholdlogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdlogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertspecalerttypelogsthresholdlogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdlogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsthresholdlogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsthresholdlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsthresholdlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.noDataPolicy
<sup><sup>[↩ Parent](#alertspecalerttypelogsthreshold)</sup></sup>



User configuration to decide how to treat and what state to give to an alert with no data. Applies only when the alert's alertDefProperties.groupByKeys contains at least one key: an alert without group-by keys evaluates a time window with no matching logs as a count of 0 against its threshold, whatever this policy says.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          The state to which the alert falls back to when theres no data (replaces UndetectedValuesManagement - this feature is being released gradually and might not be available for all customers yet)<br/>
          <br/>
            <i>Enum</i>: ok, alerting, keepLast, noData<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRetireSeconds</b></td>
        <td>integer</td>
        <td>
          The timeframe in seconds for auto retiring values that were detected as no-data. accepts only multiples of 60 seconds<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsThreshold.undetectedValuesManagement
<sup><sup>[↩ Parent](#alertspecalerttypelogsthreshold)</sup></sup>



Configuration for handling the undetected values in the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoRetireTimeframe</b></td>
        <td>enum</td>
        <td>
          The timeframe for auto-retiring the alert when undetected values are detected<br/>
          <br/>
            <i>Enum</i>: never, 5m, 10m, 1h, 2h, 6h, 12h, 24h<br/>
            <i>Default</i>: never<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>triggerUndetectedValues</b></td>
        <td>boolean</td>
        <td>
          Should trigger the alert when undetected values are detected<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for time-relative log threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>ignoreInfinity</b></td>
        <td>boolean</td>
        <td>
          Ignore infinity values in the alert<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdlogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the time-relative alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The notification payload filter.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdundetectedvaluesmanagement">undetectedValuesManagement</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling the undetected values in the alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.logsFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethreshold)</sup></sup>



The filter to match log entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdlogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethresholdlogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethresholdlogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethresholdlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethreshold)</sup></sup>



AlertLogsTimeRelativeRule is the LogsTimeRelativeRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the time-relative alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogstimerelativethresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethresholdrulesindex)</sup></sup>



The condition for the time-relative alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>comparedTo</b></td>
        <td>enum</td>
        <td>
          The time frame to compare the current value against<br/>
          <br/>
            <i>Enum</i>: previousHour, sameHourYesterday, sameHourLastWeek, yesterday, sameDayLastWeek, sameDayLastMonth<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethresholdrulesindex)</sup></sup>



The override settings for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsTimeRelativeThreshold.undetectedValuesManagement
<sup><sup>[↩ Parent](#alertspecalerttypelogstimerelativethreshold)</sup></sup>



Configuration for handling the undetected values in the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoRetireTimeframe</b></td>
        <td>enum</td>
        <td>
          The timeframe for auto-retiring the alert when undetected values are detected<br/>
          <br/>
            <i>Enum</i>: never, 5m, 10m, 1h, 2h, 6h, 12h, 24h<br/>
            <i>Default</i>: never<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>triggerUndetectedValues</b></td>
        <td>boolean</td>
        <td>
          Should trigger the alert when undetected values are detected<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for alerts based on unique log value counts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecountlogsfilter">logsFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match log entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecountrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the log unique count alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>uniqueCountKeypath</b></td>
        <td>string</td>
        <td>
          The keypath in the logs to be used for unique count<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>maxUniqueCountPerGroupByKey</b></td>
        <td>integer</td>
        <td>
          The maximum unique count per group by key<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          The filter to specify which fields to include in the notification payload<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount.logsFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsuniquecount)</sup></sup>



The filter to match log entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecountlogsfiltersimplefilter">simpleFilter</a></b></td>
        <td>object</td>
        <td>
          A simple filter that uses a Lucene query and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount.logsFilter.simpleFilter
<sup><sup>[↩ Parent](#alertspecalerttypelogsuniquecountlogsfilter)</sup></sup>



A simple filter that uses a Lucene query and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfilters">labelFilters</a></b></td>
        <td>object</td>
        <td>
          Filters for application name, subsystem name, and log severities<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>luceneQuery</b></td>
        <td>string</td>
        <td>
          The lucene query.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount.logsFilter.simpleFilter.labelFilters
<sup><sup>[↩ Parent](#alertspecalerttypelogsuniquecountlogsfiltersimplefilter)</sup></sup>



Filters for application name, subsystem name, and log severities

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          The application name.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>severity</b></td>
        <td>[]enum</td>
        <td>
          The severities.<br/>
          <br/>
            <i>Enum</i>: debug, info, warning, error, critical, verbose<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          The subsystem name.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount.logsFilter.simpleFilter.labelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount.logsFilter.simpleFilter.labelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsuniquecountlogsfiltersimplefilterlabelfilters)</sup></sup>



AlertLabelFilterType is the LabelFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: is, includes, endsWith, startsWith<br/>
            <i>Default</i>: is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          The value of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypelogsuniquecount)</sup></sup>



AlertLogsUniqueCountRule is the LogsUniqueCountRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecountrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for detecting unique counts in logs.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypelogsuniquecountrulesindex)</sup></sup>



The condition for detecting unique counts in logs.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>threshold</b></td>
        <td>integer</td>
        <td>
          The maximum unique count<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypelogsuniquecountrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the unique count alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.logsUniqueCount.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertspecalerttypelogsuniquecountrulesindexcondition)</sup></sup>



The time window for the unique count alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 1m, 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricAnomaly
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for metric-based anomaly detection alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypemetricanomalymetricfilter">metricFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match metric entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricanomalyrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the metric anomaly alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricanomalyanomalyalertsettings">anomalyAlertSettings</a></b></td>
        <td>object</td>
        <td>
          Configuration for anomaly alert settings.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricAnomaly.metricFilter
<sup><sup>[↩ Parent](#alertspecalerttypemetricanomaly)</sup></sup>



The filter to match metric entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>promql</b></td>
        <td>string</td>
        <td>
          A PromQL filter for metrics<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricAnomaly.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypemetricanomaly)</sup></sup>



AlertMetricAnomalyRule is the MetricAnomalyRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypemetricanomalyrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the metric anomaly alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricAnomaly.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypemetricanomalyrulesindex)</sup></sup>



The condition for the metric anomaly alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert.<br/>
          <br/>
            <i>Enum</i>: moreThanUsual, lessThanUsual<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>forOverPct</b></td>
        <td>integer</td>
        <td>
          The percentage of the metric that must exceed the threshold to trigger the alert<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Maximum</i>: 100<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>minNonNullValuesPct</b></td>
        <td>integer</td>
        <td>
          The percentage of non-null values required to trigger the alert<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Maximum</i>: 100<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricanomalyrulesindexconditionofthelast">ofTheLast</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.dynamicDuration) ? 1 : 0) + (has(self.specificValue) ? 1 : 0) == 1: Exactly one of dynamicDuration, specificValue must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricAnomaly.rules[index].condition.ofTheLast
<sup><sup>[↩ Parent](#alertspecalerttypemetricanomalyrulesindexcondition)</sup></sup>



The time window for the alert condition.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dynamicDuration</b></td>
        <td>string</td>
        <td>
          The time window as a dynamic value<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          The time window as a specific value<br/>
          <br/>
            <i>Enum</i>: 1m, 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricAnomaly.anomalyAlertSettings
<sup><sup>[↩ Parent](#alertspecalerttypemetricanomaly)</sup></sup>



Configuration for anomaly alert settings.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>percentageOfDeviation</b></td>
        <td>int or string</td>
        <td>
          The percentage of deviation from the baseline for triggering the alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for metric-based threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypemetricthresholdmetricfilter">metricFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match metric entries for the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricthresholdmissingvalues">missingValues</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling missing values in the alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricthresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the metric threshold alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>evaluationDelayMs</b></td>
        <td>integer</td>
        <td>
          The delay in milliseconds before evaluating the alert condition<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricthresholdnodatapolicy">noDataPolicy</a></b></td>
        <td>object</td>
        <td>
          User configuration to decide how to treat and what state to give to an alert with no data.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricthresholdundetectedvaluesmanagement">undetectedValuesManagement</a></b></td>
        <td>object</td>
        <td>
          Configuration for handling undetected values in the alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold.metricFilter
<sup><sup>[↩ Parent](#alertspecalerttypemetricthreshold)</sup></sup>



The filter to match metric entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>promql</b></td>
        <td>string</td>
        <td>
          A PromQL filter for metrics<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold.missingValues
<sup><sup>[↩ Parent](#alertspecalerttypemetricthreshold)</sup></sup>



Configuration for handling missing values in the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minNonNullValuesPct</b></td>
        <td>integer</td>
        <td>
          If set, specifies the minimum percentage of non-null values required for the alert to be triggered<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Maximum</i>: 100<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>replaceWithZero</b></td>
        <td>boolean</td>
        <td>
          If set to true, missing values will be replaced with zero<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypemetricthreshold)</sup></sup>



AlertMetricThresholdRule is the MetricThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypemetricthresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the metric threshold alert<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricthresholdrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          Alert override settings<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypemetricthresholdrulesindex)</sup></sup>



The condition for the metric threshold alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of the alert condition<br/>
          <br/>
            <i>Enum</i>: moreThan, lessThan, moreThanOrEquals, lessThanOrEquals, equals, notEquals<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>forOverPct</b></td>
        <td>integer</td>
        <td>
          The percentage of values that must exceed the threshold to trigger the alert<br/>
          <br/>
            <i>Format</i>: int32<br/>
            <i>Maximum</i>: 100<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypemetricthresholdrulesindexconditionofthelast">ofTheLast</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.dynamicDuration) ? 1 : 0) + (has(self.specificValue) ? 1 : 0) == 1: Exactly one of dynamicDuration, specificValue must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold.rules[index].condition.ofTheLast
<sup><sup>[↩ Parent](#alertspecalerttypemetricthresholdrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dynamicDuration</b></td>
        <td>string</td>
        <td>
          The time window as a dynamic value<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          The time window as a specific value<br/>
          <br/>
            <i>Enum</i>: 1m, 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold.rules[index].override
<sup><sup>[↩ Parent](#alertspecalerttypemetricthresholdrulesindex)</sup></sup>



Alert override settings

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold.noDataPolicy
<sup><sup>[↩ Parent](#alertspecalerttypemetricthreshold)</sup></sup>



User configuration to decide how to treat and what state to give to an alert with no data.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>state</b></td>
        <td>enum</td>
        <td>
          The state to which the alert falls back to when theres no data (replaces UndetectedValuesManagement - this feature is being released gradually and might not be available for all customers yet)<br/>
          <br/>
            <i>Enum</i>: ok, alerting, keepLast, noData<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>autoRetireSeconds</b></td>
        <td>integer</td>
        <td>
          The timeframe in seconds for auto retiring values that were detected as no-data. accepts only multiples of 60 seconds<br/>
          <br/>
            <i>Format</i>: int32<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.metricThreshold.undetectedValuesManagement
<sup><sup>[↩ Parent](#alertspecalerttypemetricthreshold)</sup></sup>



Configuration for handling undetected values in the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoRetireTimeframe</b></td>
        <td>enum</td>
        <td>
          The timeframe for auto-retiring the alert when undetected values are detected<br/>
          <br/>
            <i>Enum</i>: never, 5m, 10m, 1h, 2h, 6h, 12h, 24h<br/>
            <i>Default</i>: never<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>triggerUndetectedValues</b></td>
        <td>boolean</td>
        <td>
          Should trigger the alert when undetected values are detected<br/>
          <br/>
            <i>Default</i>: false<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for SLO-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholdslodefinition">sloDefinition</a></b></td>
        <td>object</td>
        <td>
          SLO definition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnrate">burnRate</a></b></td>
        <td>object</td>
        <td>
          Burn rate threshold<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeslothresholderrorbudget">errorBudget</a></b></td>
        <td>object</td>
        <td>
          Error budget threshold<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.sloDefinition
<sup><sup>[↩ Parent](#alertspecalerttypeslothreshold)</sup></sup>



SLO definition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholdslodefinitionsloref">sloRef</a></b></td>
        <td>object</td>
        <td>
          The SLO ID
It refers to a SLO by backend id, backend name, or custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.sloDefinition.sloRef
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdslodefinition)</sup></sup>



The SLO ID
It refers to a SLO by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholdslodefinitionslorefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) != has(self.name): One of id or name is required</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeslothresholdslodefinitionslorefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.sloDefinition.sloRef.backendRef
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdslodefinitionsloref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.sloDefinition.sloRef.resourceRef
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdslodefinitionsloref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate
<sup><sup>[↩ Parent](#alertspecalerttypeslothreshold)</sup></sup>



Burn rate threshold

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnraterulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the burn rate threshold<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnratetype">type</a></b></td>
        <td>object</td>
        <td>
          AlertBurnRateThresholdType holds the type fields of the released CR.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.dual) ? 1 : 0) + (has(self.single) ? 1 : 0) == 1: Exactly one of dual, single must be set</li>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdburnrate)</sup></sup>



AlertSloThresholdRule is the SloThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnraterulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition for the SLO threshold rule<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnraterulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdburnraterulesindex)</sup></sup>



Condition for the SLO threshold rule

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          Threshold value.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate.rules[index].override
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdburnraterulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate.type
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdburnrate)</sup></sup>



AlertBurnRateThresholdType holds the type fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnratetypedual">dual</a></b></td>
        <td>object</td>
        <td>
          Burn rate type dual<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnratetypesingle">single</a></b></td>
        <td>object</td>
        <td>
          Burn rate type single<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate.type.dual
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdburnratetype)</sup></sup>



Burn rate type dual

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnratetypedualtimeduration">timeDuration</a></b></td>
        <td>object</td>
        <td>
          Configuration for time duration<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate.type.dual.timeDuration
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdburnratetypedual)</sup></sup>



Configuration for time duration

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>duration</b></td>
        <td>integer</td>
        <td>
          The duration value<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>unit</b></td>
        <td>enum</td>
        <td>
          The unit of the duration<br/>
          <br/>
            <i>Enum</i>: unspecified, hours<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate.type.single
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdburnratetype)</sup></sup>



Burn rate type single

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholdburnratetypesingletimeduration">timeDuration</a></b></td>
        <td>object</td>
        <td>
          Configuration for time duration<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.burnRate.type.single.timeDuration
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholdburnratetypesingle)</sup></sup>



Configuration for time duration

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>duration</b></td>
        <td>integer</td>
        <td>
          The duration value<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>unit</b></td>
        <td>enum</td>
        <td>
          The unit of the duration<br/>
          <br/>
            <i>Enum</i>: unspecified, hours<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.errorBudget
<sup><sup>[↩ Parent](#alertspecalerttypeslothreshold)</sup></sup>



Error budget threshold

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholderrorbudgetrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the error budget threshold<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.errorBudget.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholderrorbudget)</sup></sup>



AlertSloThresholdRule is the SloThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypeslothresholderrorbudgetrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          Condition for the SLO threshold rule<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypeslothresholderrorbudgetrulesindexoverride">override</a></b></td>
        <td>object</td>
        <td>
          The override settings for the alert<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.errorBudget.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholderrorbudgetrulesindex)</sup></sup>



Condition for the SLO threshold rule

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>threshold</b></td>
        <td>int or string</td>
        <td>
          Threshold value.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.sloThreshold.errorBudget.rules[index].override
<sup><sup>[↩ Parent](#alertspecalerttypeslothresholderrorbudgetrulesindex)</sup></sup>



The override settings for the alert

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          The priority of the alert definition<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for immediate tracing-based alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          Notification payload field filter<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfilter">tracingFilter</a></b></td>
        <td>object</td>
        <td>
          A filter to match trace entries for immediate alerts<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediate)</sup></sup>



A filter to match trace entries for immediate alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfiltersimple">simple</a></b></td>
        <td>object</td>
        <td>
          Simple filter using latency threshold and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter.simple
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediatetracingfilter)</sup></sup>



Simple filter using latency threshold and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>latencyThresholdMs</b></td>
        <td>integer</td>
        <td>
          The latency threshold to filter traces in milliseconds<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters">tracingLabelFilters</a></b></td>
        <td>object</td>
        <td>
          Trace label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediatetracingfiltersimple)</sup></sup>



Trace label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by application names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersoperationnameindex">operationName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by operation names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersservicenameindex">serviceName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by service names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersspanfieldsindex">spanFields</a></b></td>
        <td>[]object</td>
        <td>
          Filter by span fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by subsystem names<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.operationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.serviceName[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.spanFields[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingSpanFieldsFilterType is the TracingSpanFieldsFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersspanfieldsindexfiltertype">filterType</a></b></td>
        <td>object</td>
        <td>
          The FilterType to filter by.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the span field to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.spanFields[index].filterType
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfiltersspanfieldsindex)</sup></sup>



The FilterType to filter by.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingImmediate.tracingFilter.simple.tracingLabelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingimmediatetracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold
<sup><sup>[↩ Parent](#alertspecalerttype)</sup></sup>



Configuration for tracing-based threshold alerts

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          The rules for the trace threshold alert.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notificationPayloadFilter</b></td>
        <td>[]string</td>
        <td>
          Notification payload field filter<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfilter">tracingFilter</a></b></td>
        <td>object</td>
        <td>
          The filter to match trace entries for the alert.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.rules[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingthreshold)</sup></sup>



AlertTracingThresholdRule is the TracingThresholdRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdrulesindexcondition">condition</a></b></td>
        <td>object</td>
        <td>
          The condition for the threshold alert.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.rules[index].condition
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdrulesindex)</sup></sup>



The condition for the threshold alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>spanAmount</b></td>
        <td>int or string</td>
        <td>
          The threshold value for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdrulesindexconditiontimewindow">timeWindow</a></b></td>
        <td>object</td>
        <td>
          The time window for the alert condition<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>conditionType</b></td>
        <td>enum</td>
        <td>
          The type of condition for the alert<br/>
          <br/>
            <i>Enum</i>: moreThan<br/>
            <i>Default</i>: moreThan<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.rules[index].condition.timeWindow
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdrulesindexcondition)</sup></sup>



The time window for the alert condition

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>specificValue</b></td>
        <td>enum</td>
        <td>
          A time window defined by a specific value<br/>
          <br/>
            <i>Enum</i>: 5m, 10m, 15m, 20m, 30m, 1h, 2h, 4h, 6h, 12h, 24h, 36h<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter
<sup><sup>[↩ Parent](#alertspecalerttypetracingthreshold)</sup></sup>



The filter to match trace entries for the alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfiltersimple">simple</a></b></td>
        <td>object</td>
        <td>
          Simple filter using latency threshold and label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter.simple
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdtracingfilter)</sup></sup>



Simple filter using latency threshold and label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>latencyThresholdMs</b></td>
        <td>integer</td>
        <td>
          The latency threshold to filter traces in milliseconds<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters">tracingLabelFilters</a></b></td>
        <td>object</td>
        <td>
          Trace label filters<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdtracingfiltersimple)</sup></sup>



Trace label filters

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersapplicationnameindex">applicationName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by application names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersoperationnameindex">operationName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by operation names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersservicenameindex">serviceName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by service names<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersspanfieldsindex">spanFields</a></b></td>
        <td>[]object</td>
        <td>
          Filter by span fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilterssubsystemnameindex">subsystemName</a></b></td>
        <td>[]object</td>
        <td>
          Filter by subsystem names<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.applicationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.operationName[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.serviceName[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.spanFields[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingSpanFieldsFilterType is the TracingSpanFieldsFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersspanfieldsindexfiltertype">filterType</a></b></td>
        <td>object</td>
        <td>
          The FilterType to filter by.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          The key of the span field to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.spanFields[index].filterType
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfiltersspanfieldsindex)</sup></sup>



The FilterType to filter by.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.alertType.tracingThreshold.tracingFilter.simple.tracingLabelFilters.subsystemName[index]
<sup><sup>[↩ Parent](#alertspecalerttypetracingthresholdtracingfiltersimpletracinglabelfilters)</sup></sup>



AlertTracingFilterType is the TracingFilterType object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>operation</b></td>
        <td>enum</td>
        <td>
          The operation to perform on the label value<br/>
          <br/>
            <i>Enum</i>: includes, endsWith, startsWith, isNot, is<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>values</b></td>
        <td>[]string</td>
        <td>
          The values of the label to filter by<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings
<sup><sup>[↩ Parent](#alertspec)</sup></sup>



Settings controlling how the alert interacts with cases. When omitted on create, defaults apply (case auto-resolve enabled, no enrichment queries, no case destinations). Replace is a full overwrite: omitting this field on replace resets any previously configured case settings to those defaults. In read responses, this field is absent when no case settings were configured, meaning those same defaults are in effect.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>autoResolveMode</b></td>
        <td>enum</td>
        <td>
          Controls whether the associated case is automatically resolved when the alert resolves. Defaults to enabled when unspecified.<br/>
          <br/>
            <i>Enum</i>: enabled, disabled<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsdestinationsindex">destinations</a></b></td>
        <td>[]object</td>
        <td>
          Destinations notified about the cases opened by this alert. Independent of notificationGroup.destinations: both are delivered. Replace is a full overwrite: omitting destinations removes any previously configured case destinations.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsenrichmentqueriesindex">enrichmentQueries</a></b></td>
        <td>[]object</td>
        <td>
          Queries used to enrich the case created by this alert<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsoverrides">overrides</a></b></td>
        <td>object</td>
        <td>
          Case settings that this alert sets for the cases that it creates. When omitted, the company case settings apply. Replace is a full overwrite: omitting overrides removes the overrides.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.destinations[index]
<sup><sup>[↩ Parent](#alertspeccasesettings)</sup></sup>



AlertDefCaseDestination is the AlertDefCaseDestination object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>condition</b></td>
        <td>string</td>
        <td>
          Notification Center routing condition, rendered to true or false against the case notification context to decide whether this destination is notified. Use "true" to notify on every case notification; otherwise filter on caseMetadata.notificationReason (for example caseActivated, caseResolved, casePriorityChanged, caseUnacknowledged). The expression syntax is documented with Notification Center routing conditions.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsdestinationsindexconnector">connector</a></b></td>
        <td>object</td>
        <td>
          ID of the Notification Center connector to notify. The connector must support the CASES entity type; list compatible connectors with GET /notifications/notification-center/v1/connectors?supported_by_entity_type=CASES.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsdestinationsindexconnectorconfigoverridesindex">connectorConfigOverrides</a></b></td>
        <td>[]object</td>
        <td>
          Per-destination overrides of the connector configuration. Each item names one connector config field and a template that replaces the connector's value for this destination only. Only fields that the connector's schema marks as rendered (templated) can be overridden, for example Slack `channel`, email `emailAddresses`, PagerDuty `integrationKey`, and generic HTTPS `url`, `additionalHeaders`, and `additionalBodyFields`; any other field, an unknown field, a value of the wrong type, or a template that does not render is rejected with 400. Templates are rendered against the case notification context. Each `fieldName` must be non-empty and may appear at most once per destination; an omitted `template` is treated as an empty template. Overrides are not part of a destination's identity: two destinations with the same `connectorId`, `presetId`, and `condition` are rejected as duplicates even when their overrides differ. An empty or omitted list means no overrides: the connector's own configuration is used. Replace is a full overwrite: omitting the list removes any previously configured overrides. Order is not significant: reads return the overrides sorted by `fieldName`, each template exactly as sent, and return an empty list when the destination has no overrides.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsdestinationsindexpreset">preset</a></b></td>
        <td>object</td>
        <td>
          Optional Notification Center preset ID used to render the notification. The preset must be defined for the CASES entity type and for the selected connector's type; list compatible presets with GET /notifications/notification-center/v1/presets:summariesList?entity_type=CASES&connector_type=<type>. When omitted, the connector type's default preset is used.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.destinations[index].connector
<sup><sup>[↩ Parent](#alertspeccasesettingsdestinationsindex)</sup></sup>



ID of the Notification Center connector to notify. The connector must support the CASES entity type; list compatible connectors with GET /notifications/notification-center/v1/connectors?supported_by_entity_type=CASES.
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspeccasesettingsdestinationsindexconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsdestinationsindexconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.destinations[index].connector.backendRef
<sup><sup>[↩ Parent](#alertspeccasesettingsdestinationsindexconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.destinations[index].connector.resourceRef
<sup><sup>[↩ Parent](#alertspeccasesettingsdestinationsindexconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.destinations[index].connectorConfigOverrides[index]
<sup><sup>[↩ Parent](#alertspeccasesettingsdestinationsindex)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.destinations[index].preset
<sup><sup>[↩ Parent](#alertspeccasesettingsdestinationsindex)</sup></sup>



Optional Notification Center preset ID used to render the notification. The preset must be defined for the CASES entity type and for the selected connector's type; list compatible presets with GET /notifications/notification-center/v1/presets:summariesList?entity_type=CASES&connector_type=<type>. When omitted, the connector type's default preset is used.
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspeccasesettingsdestinationsindexpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsdestinationsindexpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.destinations[index].preset.backendRef
<sup><sup>[↩ Parent](#alertspeccasesettingsdestinationsindexpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.destinations[index].preset.resourceRef
<sup><sup>[↩ Parent](#alertspeccasesettingsdestinationsindexpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.enrichmentQueries[index]
<sup><sup>[↩ Parent](#alertspeccasesettings)</sup></sup>



AlertDefCaseEnrichmentQuery is the AlertDefCaseEnrichmentQuery object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>query</b></td>
        <td>string</td>
        <td>
          The enrichment query string<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>enum</td>
        <td>
          The query language of the enrichment query. Defaults to DataPrime when omitted.<br/>
          <br/>
            <i>Enum</i>: dataprime<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.overrides
<sup><sup>[↩ Parent](#alertspeccasesettings)</sup></sup>



Case settings that this alert sets for the cases that it creates. When omitted, the company case settings apply. Replace is a full overwrite: omitting overrides removes the overrides.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspeccasesettingsoverrideskpi">kpi</a></b></td>
        <td>object</td>
        <td>
          KPI thresholds for the cases that this alert creates. When omitted, the company KPI settings apply. When present, the value replaces the company KPI settings as a whole for these cases. An empty thresholds list turns off all KPI timers of these cases.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsoverridespriorityescalation">priorityEscalation</a></b></td>
        <td>object</td>
        <td>
          Priority escalation settings for the cases that this alert creates. When omitted, the company priority escalation settings apply. When present, the value replaces the company settings as a whole for these cases. enabled set to false turns off escalation for these cases.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.overrides.kpi
<sup><sup>[↩ Parent](#alertspeccasesettingsoverrides)</sup></sup>



KPI thresholds for the cases that this alert creates. When omitted, the company KPI settings apply. When present, the value replaces the company KPI settings as a whole for these cases. An empty thresholds list turns off all KPI timers of these cases.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspeccasesettingsoverrideskpithresholdsindex">thresholds</a></b></td>
        <td>[]object</td>
        <td>
          KPI thresholds. At most one entry for each type and priority. For each priority, the time to acknowledge must be less than or equal to the time to resolve. An empty or omitted list turns off all KPI timers of these cases.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.overrides.kpi.thresholds[index]
<sup><sup>[↩ Parent](#alertspeccasesettingsoverrideskpi)</sup></sup>



AlertDefCaseKpiThreshold is the AlertDefCaseKpiThreshold object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>priority</b></td>
        <td>enum</td>
        <td>
          Case priority to which this threshold applies. ALERT_DEF_CASE_PRIORITY_UNSPECIFIED is not accepted.<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>threshold</b></td>
        <td>string</td>
        <td>
          Time after which the KPI is breached. Whole number of seconds greater than zero, for example 300s is 5 minutes.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>enum</td>
        <td>
          KPI type to which this threshold applies. ALERT_DEF_CASE_KPI_TYPE_UNSPECIFIED is not accepted.<br/>
          <br/>
            <i>Enum</i>: timeToAcknowledge, timeToResolve, timeToUpdate<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          When false, this KPI timer does not run for cases of this priority. Defaults to false when omitted.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.overrides.priorityEscalation
<sup><sup>[↩ Parent](#alertspeccasesettingsoverrides)</sup></sup>



Priority escalation settings for the cases that this alert creates. When omitted, the company priority escalation settings apply. When present, the value replaces the company settings as a whole for these cases. enabled set to false turns off escalation for these cases.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Enable or disable priority escalation for these cases. When false, no rule is applied.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspeccasesettingsoverridespriorityescalationrulesindex">rules</a></b></td>
        <td>[]object</td>
        <td>
          Escalation rules. Each rule applies to cases at its fromPriority. At most one rule for each fromPriority. P1 cannot be a fromPriority, so the list has at most 4 rules. An empty or omitted list means that no rule applies, also when enabled is true.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.caseSettings.overrides.priorityEscalation.rules[index]
<sup><sup>[↩ Parent](#alertspeccasesettingsoverridespriorityescalation)</sup></sup>



AlertDefCasePriorityEscalationRule is the AlertDefCasePriorityEscalationRule object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fromPriority</b></td>
        <td>enum</td>
        <td>
          Priority that the case must have for this rule to apply. ALERT_DEF_CASE_PRIORITY_P1 is not accepted, because no priority is more severe. ALERT_DEF_CASE_PRIORITY_UNSPECIFIED is not accepted.<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>period</b></td>
        <td>string</td>
        <td>
          Time that a case can stay unacknowledged at fromPriority before it is escalated. Whole number of seconds greater than zero, for example 36000s is 10 hours.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>toPriority</b></td>
        <td>enum</td>
        <td>
          Priority to which the case is raised. Must be more severe than fromPriority, for example ALERT_DEF_CASE_PRIORITY_P2 when fromPriority is ALERT_DEF_CASE_PRIORITY_P3. ALERT_DEF_CASE_PRIORITY_UNSPECIFIED is not accepted.<br/>
          <br/>
            <i>Enum</i>: p1, p2, p3, p4, p5<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.dataSources[index]
<sup><sup>[↩ Parent](#alertspec)</sup></sup>



AlertDefDataSource is the AlertDefDataSource object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dataSet</b></td>
        <td>string</td>
        <td>
          File name of the dataset<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>dataSpace</b></td>
        <td>string</td>
        <td>
          Folder name of the datasource<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.incidentsSettings
<sup><sup>[↩ Parent](#alertspec)</sup></sup>



Incident creation and management settings

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition to notify about the alert<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecincidentssettingsretriggeringperiod">retriggeringPeriod</a></b></td>
        <td>object</td>
        <td>
          AlertDefIncidentSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.incidentsSettings.retriggeringPeriod
<sup><sup>[↩ Parent](#alertspecincidentssettings)</sup></sup>



AlertDefIncidentSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before the alert can be retriggered<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup
<sup><sup>[↩ Parent](#alertspec)</sup></sup>



Primary notification group for alert events

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindex">destinations</a></b></td>
        <td>[]object</td>
        <td>
          The destinations for notifications.  (Notification Center feature)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupByKeys</b></td>
        <td>[]string</td>
        <td>
          The keys to group the alerts by<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgrouprouter">router</a></b></td>
        <td>object</td>
        <td>
          The router for notifications.  (Notification Center feature)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupwebhooksindex">webhooks</a></b></td>
        <td>[]object</td>
        <td>
          The settings for webhooks associated with the alert definition<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroup)</sup></sup>



AlertNotificationDestination is the NotificationDestination object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexconnector">connector</a></b></td>
        <td>object</td>
        <td>
          The connector ID used to send notifications
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the notification should be sent<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindextriggeredroutingoverrides">triggeredRoutingOverrides</a></b></td>
        <td>object</td>
        <td>
          The routing configuration to override from the connector/preset for triggered notifications.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexpreset">preset</a></b></td>
        <td>object</td>
        <td>
          Optional preset ID for the notification destination
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexresolvedroutingoverrides">resolvedRoutingOverrides</a></b></td>
        <td>object</td>
        <td>
          Optional routing configuration to override from the connector/preset for resolved notifications.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>retriggeringPeriodMinutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before a new notification is sent for this destination<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].connector
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindex)</sup></sup>



The connector ID used to send notifications
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].connector.backendRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindexconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].connector.resourceRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindexconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].triggeredRoutingOverrides
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindex)</sup></sup>



The routing configuration to override from the connector/preset for triggered notifications.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverrides">configOverrides</a></b></td>
        <td>object</td>
        <td>
          Configuration for routing notifications<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].triggeredRoutingOverrides.configOverrides
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindextriggeredroutingoverrides)</sup></sup>



Configuration for routing notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          the payload type for the notification<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverridesconnectorconfigfieldsindex">connectorConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Connector configuration fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverridesmessageconfigfieldsindex">messageConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Notification message configuration fields<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].triggeredRoutingOverrides.configOverrides.connectorConfigFields[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverrides)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].triggeredRoutingOverrides.configOverrides.messageConfigFields[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindextriggeredroutingoverridesconfigoverrides)</sup></sup>



AlertV3MessageConfigField is the v3.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].preset
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindex)</sup></sup>



Optional preset ID for the notification destination
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].preset.backendRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindexpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].preset.resourceRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindexpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].resolvedRoutingOverrides
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindex)</sup></sup>



Optional routing configuration to override from the connector/preset for resolved notifications.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverrides">configOverrides</a></b></td>
        <td>object</td>
        <td>
          Configuration for routing notifications<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].resolvedRoutingOverrides.configOverrides
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindexresolvedroutingoverrides)</sup></sup>



Configuration for routing notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          the payload type for the notification<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverridesconnectorconfigfieldsindex">connectorConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Connector configuration fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverridesmessageconfigfieldsindex">messageConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Notification message configuration fields<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].resolvedRoutingOverrides.configOverrides.connectorConfigFields[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverrides)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.destinations[index].resolvedRoutingOverrides.configOverrides.messageConfigFields[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupdestinationsindexresolvedroutingoverridesconfigoverrides)</sup></sup>



AlertV3MessageConfigField is the v3.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.router
<sup><sup>[↩ Parent](#alertspecnotificationgroup)</sup></sup>



The router for notifications.  (Notification Center feature)

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the notification should be sent<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>mode</b></td>
        <td>enum</td>
        <td>
          How the router is chosen. The beforeCreate and beforeUpdate hooks turn it into the router id of the request: default is router_default, and routingLabels leaves the id empty.<br/>
          <br/>
            <i>Enum</i>: default, routingLabels<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.webhooks[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroup)</sup></sup>



AlertDefWebhooksSettings is the AlertDefWebhooksSettings object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupwebhooksindexintegration">integration</a></b></td>
        <td>object</td>
        <td>
          The integration type for webhook notifications<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.integrationRef) ? 1 : 0) + (has(self.recipients) ? 1 : 0) == 1: Exactly one of integrationRef, recipients must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the alert should be notified<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupwebhooksindexretriggeringperiod">retriggeringPeriod</a></b></td>
        <td>object</td>
        <td>
          AlertDefWebhooksSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.webhooks[index].integration
<sup><sup>[↩ Parent](#alertspecnotificationgroupwebhooksindex)</sup></sup>



The integration type for webhook notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupwebhooksindexintegrationintegrationref">integrationRef</a></b></td>
        <td>object</td>
        <td>
          The integration ID for the notification
It refers to a OutboundWebhook by backend id, backend name, or custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>recipients</b></td>
        <td>[]string</td>
        <td>
          The recipients for the notification.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.webhooks[index].integration.integrationRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupwebhooksindexintegration)</sup></sup>



The integration ID for the notification
It refers to a OutboundWebhook by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupwebhooksindexintegrationintegrationrefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) != has(self.name): One of id or name is required</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupwebhooksindexintegrationintegrationrefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.webhooks[index].integration.integrationRef.backendRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupwebhooksindexintegrationintegrationref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.webhooks[index].integration.integrationRef.resourceRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupwebhooksindexintegrationintegrationref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroup.webhooks[index].retriggeringPeriod
<sup><sup>[↩ Parent](#alertspecnotificationgroupwebhooksindex)</sup></sup>



AlertDefWebhooksSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before the alert can be retriggered<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index]
<sup><sup>[↩ Parent](#alertspec)</sup></sup>



AlertDefNotificationGroup is the AlertDefNotificationGroup object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindex">destinations</a></b></td>
        <td>[]object</td>
        <td>
          The destinations for notifications.  (Notification Center feature)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupByKeys</b></td>
        <td>[]string</td>
        <td>
          The keys to group the alerts by<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexrouter">router</a></b></td>
        <td>object</td>
        <td>
          The router for notifications.  (Notification Center feature)<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexwebhooksindex">webhooks</a></b></td>
        <td>[]object</td>
        <td>
          The settings for webhooks associated with the alert definition<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindex)</sup></sup>



AlertNotificationDestination is the NotificationDestination object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexconnector">connector</a></b></td>
        <td>object</td>
        <td>
          The connector ID used to send notifications
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the notification should be sent<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverrides">triggeredRoutingOverrides</a></b></td>
        <td>object</td>
        <td>
          The routing configuration to override from the connector/preset for triggered notifications.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexpreset">preset</a></b></td>
        <td>object</td>
        <td>
          Optional preset ID for the notification destination
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverrides">resolvedRoutingOverrides</a></b></td>
        <td>object</td>
        <td>
          Optional routing configuration to override from the connector/preset for resolved notifications.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>retriggeringPeriodMinutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before a new notification is sent for this destination<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].connector
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindex)</sup></sup>



The connector ID used to send notifications
It refers to a Connector: by backendRef.id, or by resourceRef, a Connector custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexconnectorbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexconnectorresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].connector.backendRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindexconnector)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].connector.resourceRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindexconnector)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].triggeredRoutingOverrides
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindex)</sup></sup>



The routing configuration to override from the connector/preset for triggered notifications.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverrides">configOverrides</a></b></td>
        <td>object</td>
        <td>
          Configuration for routing notifications<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].triggeredRoutingOverrides.configOverrides
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverrides)</sup></sup>



Configuration for routing notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          the payload type for the notification<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverridesconnectorconfigfieldsindex">connectorConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Connector configuration fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverridesmessageconfigfieldsindex">messageConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Notification message configuration fields<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].triggeredRoutingOverrides.configOverrides.connectorConfigFields[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverrides)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].triggeredRoutingOverrides.configOverrides.messageConfigFields[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindextriggeredroutingoverridesconfigoverrides)</sup></sup>



AlertV3MessageConfigField is the v3.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].preset
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindex)</sup></sup>



Optional preset ID for the notification destination
It refers to a Preset: by backendRef.id, or by resourceRef, a Preset custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexpresetbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          BackendRef is a reference to a backend resource.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexpresetresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          ResourceRef is a reference to a Kubernetes resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].preset.backendRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindexpreset)</sup></sup>



BackendRef is a reference to a backend resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].preset.resourceRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindexpreset)</sup></sup>



ResourceRef is a reference to a Kubernetes resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].resolvedRoutingOverrides
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindex)</sup></sup>



Optional routing configuration to override from the connector/preset for resolved notifications.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverrides">configOverrides</a></b></td>
        <td>object</td>
        <td>
          Configuration for routing notifications<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].resolvedRoutingOverrides.configOverrides
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverrides)</sup></sup>



Configuration for routing notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>payloadType</b></td>
        <td>string</td>
        <td>
          the payload type for the notification<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverridesconnectorconfigfieldsindex">connectorConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Connector configuration fields<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverridesmessageconfigfieldsindex">messageConfigFields</a></b></td>
        <td>[]object</td>
        <td>
          Notification message configuration fields<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].resolvedRoutingOverrides.configOverrides.connectorConfigFields[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverrides)</sup></sup>



AlertV3ConnectorConfigField is the v3.ConnectorConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].destinations[index].resolvedRoutingOverrides.configOverrides.messageConfigFields[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexdestinationsindexresolvedroutingoverridesconfigoverrides)</sup></sup>



AlertV3MessageConfigField is the v3.MessageConfigField object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>fieldName</b></td>
        <td>string</td>
        <td>
          The name of the configuration field<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>template</b></td>
        <td>string</td>
        <td>
          The template for the configuration field<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].router
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindex)</sup></sup>



The router for notifications.  (Notification Center feature)

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the notification should be sent<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>mode</b></td>
        <td>enum</td>
        <td>
          How the router is chosen. The beforeCreate and beforeUpdate hooks turn it into the router id of the request: default is router_default, and routingLabels leaves the id empty.<br/>
          <br/>
            <i>Enum</i>: default, routingLabels<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].webhooks[index]
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindex)</sup></sup>



AlertDefWebhooksSettings is the AlertDefWebhooksSettings object of the API.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexwebhooksindexintegration">integration</a></b></td>
        <td>object</td>
        <td>
          The integration type for webhook notifications<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.integrationRef) ? 1 : 0) + (has(self.recipients) ? 1 : 0) == 1: Exactly one of integrationRef, recipients must be set</li>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>notifyOn</b></td>
        <td>enum</td>
        <td>
          The condition under which the alert should be notified<br/>
          <br/>
            <i>Enum</i>: triggeredOnly, triggeredAndResolved<br/>
            <i>Default</i>: triggeredOnly<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexwebhooksindexretriggeringperiod">retriggeringPeriod</a></b></td>
        <td>object</td>
        <td>
          AlertDefWebhooksSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].webhooks[index].integration
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexwebhooksindex)</sup></sup>



The integration type for webhook notifications

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexwebhooksindexintegrationintegrationref">integrationRef</a></b></td>
        <td>object</td>
        <td>
          The integration ID for the notification
It refers to a OutboundWebhook by backend id, backend name, or custom resource.<br/>
          <br/>
            <i>Validations</i>:<li>has(self.backendRef) != has(self.resourceRef): Exactly one of backendRef or resourceRef must be set</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>recipients</b></td>
        <td>[]string</td>
        <td>
          The recipients for the notification.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].webhooks[index].integration.integrationRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexwebhooksindexintegration)</sup></sup>



The integration ID for the notification
It refers to a OutboundWebhook by backend id, backend name, or custom resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexwebhooksindexintegrationintegrationrefbackendref">backendRef</a></b></td>
        <td>object</td>
        <td>
          <br/>
          <br/>
            <i>Validations</i>:<li>has(self.id) != has(self.name): One of id or name is required</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#alertspecnotificationgroupexcessindexwebhooksindexintegrationintegrationrefresourceref">resourceRef</a></b></td>
        <td>object</td>
        <td>
          Reference to a Coralogix resource within the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].webhooks[index].integration.integrationRef.backendRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexwebhooksindexintegrationintegrationref)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>integer</td>
        <td>
          <br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].webhooks[index].integration.integrationRef.resourceRef
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexwebhooksindexintegrationintegrationref)</sup></sup>



Reference to a Coralogix resource within the cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the resource (not id).<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>namespace</b></td>
        <td>string</td>
        <td>
          Kubernetes namespace.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.notificationGroupExcess[index].webhooks[index].retriggeringPeriod
<sup><sup>[↩ Parent](#alertspecnotificationgroupexcessindexwebhooksindex)</sup></sup>



AlertDefWebhooksSettingsRetriggeringPeriod holds the retriggeringPeriod fields of the released CR.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>minutes</b></td>
        <td>integer</td>
        <td>
          The time in minutes before the alert can be retriggered<br/>
          <br/>
            <i>Format</i>: int64<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.schedule
<sup><sup>[↩ Parent](#alertspec)</sup></sup>



Alert activity schedule. Will be activated all the time if not specified.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>timeZone</b></td>
        <td>string</td>
        <td>
          Time zone, as a UTC offset. It is ignored when activeOn.timeZone is set.<br/>
          <br/>
            <i>Default</i>: UTC+00<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#alertspecscheduleactiveon">activeOn</a></b></td>
        <td>object</td>
        <td>
          Schedule to have the alert active.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.spec.schedule.activeOn
<sup><sup>[↩ Parent](#alertspecschedule)</sup></sup>



Schedule to have the alert active.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>dayOfWeek</b></td>
        <td>[]enum</td>
        <td>
          <br/>
          <br/>
            <i>Enum</i>: sunday, monday, tuesday, wednesday, thursday, friday, saturday<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>endTime</b></td>
        <td>string</td>
        <td>
          Time of day.<br/>
          <br/>
            <i>Default</i>: 23:59<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>startTime</b></td>
        <td>string</td>
        <td>
          Time of day.<br/>
          <br/>
            <i>Default</i>: 00:00<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>timeZone</b></td>
        <td>string</td>
        <td>
          Time zone of the schedule, as an IANA Time Zone Database name such as `Europe/Berlin`. The days of the week, start time and end time are wall-clock time in this zone, and daylight saving time is applied automatically. The name must be spelled as in the IANA database; fixed UTC offsets such as `+02:00` or `UTC+2` are rejected. When it is set, schedule.timeZone is ignored.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.status
<sup><sup>[↩ Parent](#alert)</sup></sup>



AlertStatus defines the observed state of a Alert.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#alertstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>printableStatus</b></td>
        <td>string</td>
        <td>
          <br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Alert.status.conditions[index]
<sup><sup>[↩ Parent](#alertstatus)</sup></sup>



Condition contains details for one aspect of the current state of this API Resource.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          lastTransitionTime is the last time the condition transitioned from one status to another.
This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          message is a human readable message indicating details about the transition.
This may be an empty string.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          reason contains a programmatic identifier indicating the reason for the condition's last transition.
Producers of specific condition types may define expected values and meanings for this field,
and whether the values are considered a guaranteed API.
The value should be a CamelCase string.
This field may not be empty.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>status</b></td>
        <td>enum</td>
        <td>
          status of the condition, one of True, False, Unknown.<br/>
          <br/>
            <i>Enum</i>: True, False, Unknown<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          type of condition in CamelCase or in foo.example.com/CamelCase.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.
For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
with respect to the current state of the instance.<br/>
          <br/>
            <i>Format</i>: int64<br/>
            <i>Minimum</i>: 0<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>
