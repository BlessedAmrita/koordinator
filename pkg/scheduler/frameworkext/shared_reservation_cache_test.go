/*
Copyright 2022 The Koordinator Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package frameworkext

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/client-go/informers"
	kubefake "k8s.io/client-go/kubernetes/fake"
	"k8s.io/kubernetes/pkg/scheduler/framework"
	"k8s.io/kubernetes/pkg/scheduler/framework/plugins/defaultbinder"
	"k8s.io/kubernetes/pkg/scheduler/framework/plugins/queuesort"
	frameworkruntime "k8s.io/kubernetes/pkg/scheduler/framework/runtime"
	schedulertesting "k8s.io/kubernetes/pkg/scheduler/testing/framework"

	koordfake "github.com/koordinator-sh/koordinator/pkg/client/clientset/versioned/fake"
	koordinatorinformers "github.com/koordinator-sh/koordinator/pkg/client/informers/externalversions"
)

func makeTestFramework(t *testing.T, profileName string) framework.Framework {
	t.Helper()
	fakeClient := kubefake.NewSimpleClientset()
	sharedInformerFactory := informers.NewSharedInformerFactory(fakeClient, 0)
	registeredPlugins := []schedulertesting.RegisterPluginFunc{
		schedulertesting.RegisterBindPlugin(defaultbinder.Name, defaultbinder.New),
		schedulertesting.RegisterQueueSortPlugin(queuesort.Name, queuesort.New),
	}
	fh, err := schedulertesting.NewFramework(
		context.TODO(),
		registeredPlugins,
		profileName,
		frameworkruntime.WithClientSet(fakeClient),
		frameworkruntime.WithInformerFactory(sharedInformerFactory),
	)
	assert.NoError(t, err)
	return fh
}

// TestSharedReservationCache_TwoProfilesSameInstance verifies that two extenders built
// from the same factory with WithSharedReservationCache return the identical cache pointer.
func TestSharedReservationCache_TwoProfilesSameInstance(t *testing.T) {
	koordClientSet := koordfake.NewSimpleClientset()
	koordSharedInformerFactory := koordinatorinformers.NewSharedInformerFactory(koordClientSet, 0)

	sharedCache := NewFakeReservationCache()

	factory, err := NewFrameworkExtenderFactory(
		WithKoordinatorClientSet(koordClientSet),
		WithKoordinatorSharedInformerFactory(koordSharedInformerFactory),
		WithSharedReservationCache(sharedCache),
	)
	assert.NoError(t, err)

	ext1 := factory.NewFrameworkExtender(makeTestFramework(t, "profile-a"))
	ext2 := factory.NewFrameworkExtender(makeTestFramework(t, "profile-b"))

	handle1 := ext1.(ExtendedHandle)
	handle2 := ext2.(ExtendedHandle)

	assert.Same(t, sharedCache, handle1.GetSharedReservationCache(), "profile-a extender should return the shared cache")
	assert.Same(t, sharedCache, handle2.GetSharedReservationCache(), "profile-b extender should return the shared cache")
}

// TestSharedReservationCache_WithoutOption_ReturnsNil verifies that omitting
// WithSharedReservationCache causes GetSharedReservationCache to return nil.
func TestSharedReservationCache_WithoutOption_ReturnsNil(t *testing.T) {
	koordClientSet := koordfake.NewSimpleClientset()
	koordSharedInformerFactory := koordinatorinformers.NewSharedInformerFactory(koordClientSet, 0)

	factory, err := NewFrameworkExtenderFactory(
		WithKoordinatorClientSet(koordClientSet),
		WithKoordinatorSharedInformerFactory(koordSharedInformerFactory),
	)
	assert.NoError(t, err)

	ext := factory.NewFrameworkExtender(makeTestFramework(t, "default"))

	handle := ext.(ExtendedHandle)
	assert.Nil(t, handle.GetSharedReservationCache(), "GetSharedReservationCache should return nil when option is not set")
}
